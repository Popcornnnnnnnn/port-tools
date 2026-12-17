package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var errLaunchdServiceNotFound = errors.New("launchd service is no longer loaded")

type launchdJobMetadata struct {
	Label               string
	Domain              string
	PlistPath           string
	Type                string
	KeepAlive           bool
	AbandonProcessGroup bool
	LaunchOnlyOnce      bool
}

type cachedLaunchdPrint struct {
	jobPID    int
	metadata  launchdJobMetadata
	valid     bool
	expiresAt time.Time
}

var (
	launchdLabelPattern    = regexp.MustCompile(`^[A-Za-z0-9._@-]+$`)
	launchdDomainPattern   = regexp.MustCompile(`^(gui|user)/[0-9]+$`)
	homebrewFormulaPattern = regexp.MustCompile(`^[A-Za-z0-9@._+-]+$`)

	launchdListCache = struct {
		sync.Mutex
		jobs      map[int]string
		ppids     map[int]int
		expiresAt time.Time
	}{}

	launchdPrintCache = struct {
		sync.Mutex
		entries map[string]cachedLaunchdPrint
	}{entries: map[string]cachedLaunchdPrint{}}
)

func currentLaunchdDomain() string {
	return fmt.Sprintf("gui/%d", os.Getuid())
}

func parseLaunchctlList(output string) map[int]string {
	jobs := map[int]string{}
	for index, rawLine := range strings.Split(output, "\n") {
		if index == 0 && strings.HasPrefix(strings.TrimSpace(rawLine), "PID") {
			continue
		}
		if strings.TrimSpace(rawLine) == "" {
			continue
		}
		parts := strings.SplitN(rawLine, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || pid <= 0 {
			continue
		}
		label := strings.TrimSpace(parts[2])
		if label == "" {
			continue
		}
		jobs[pid] = label
	}
	return jobs
}

func parsePIDParentMap(output string) map[int]int {
	ppids := map[int]int{}
	for _, rawLine := range strings.Split(output, "\n") {
		fields := strings.Fields(strings.TrimSpace(rawLine))
		if len(fields) < 2 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		ppid, ppidErr := strconv.Atoi(fields[1])
		if pidErr != nil || ppidErr != nil || pid <= 0 {
			continue
		}
		ppids[pid] = ppid
	}
	return ppids
}

func parseLaunchctlPrint(label, defaultDomain, output string) (launchdJobMetadata, bool) {
	if strings.TrimSpace(output) == "" {
		return launchdJobMetadata{}, false
	}
	meta := launchdJobMetadata{
		Label:  label,
		Domain: defaultDomain,
	}
	inSemaphores := false
	for _, rawLine := range strings.Split(output, "\n") {
		if inSemaphores {
			if strings.HasPrefix(rawLine, "\t}") {
				inSemaphores = false
				continue
			}
			lower := strings.ToLower(strings.TrimSpace(rawLine))
			if strings.Contains(lower, "successful exit => 0") ||
				strings.Contains(lower, "crashed => 1") ||
				strings.Contains(lower, "path state") ||
				strings.Contains(lower, "network state") ||
				strings.Contains(lower, "other job") {
				meta.KeepAlive = true
			}
			continue
		}
		// Only inspect top-level fields (exactly one leading tab) so nested
		// coalition/trigger blocks cannot overwrite the job's own type or path.
		if !strings.HasPrefix(rawLine, "\t") || strings.HasPrefix(rawLine, "\t\t") {
			continue
		}
		line := strings.TrimSpace(rawLine)
		if line == "semaphores = {" {
			inSemaphores = true
			continue
		}
		key, value, ok := strings.Cut(line, " = ")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "type":
			if meta.Type == "" {
				meta.Type = value
			}
		case "path":
			if meta.PlistPath == "" && strings.HasPrefix(value, "/") {
				meta.PlistPath = value
			}
		case "domain":
			if fields := strings.Fields(value); len(fields) > 0 {
				meta.Domain = fields[0]
			}
		case "properties":
			for _, part := range strings.Split(value, "|") {
				switch strings.ToLower(strings.TrimSpace(part)) {
				case "keepalive":
					meta.KeepAlive = true
				case "abandon process group":
					meta.AbandonProcessGroup = true
				case "launch only once":
					meta.LaunchOnlyOnce = true
				}
			}
		}
	}
	if meta.LaunchOnlyOnce {
		meta.KeepAlive = false
	}
	return meta, meta.Type != ""
}

func launchdJobFromMetadata(meta launchdJobMetadata, jobPID, depth int) (ManagementRecord, bool) {
	switch meta.Type {
	case "LaunchAgent":
	case "Submitted":
		if meta.LaunchOnlyOnce {
			return ManagementRecord{}, false
		}
	default:
		return ManagementRecord{}, false
	}
	// Descendants inherit launchd attribution only from KeepAlive agents that
	// own their process group; non-KeepAlive launchers (e.g. CI runners, login
	// scripts) and AbandonProcessGroup session managers do not supervise child
	// listeners on exit.
	if depth > 0 && (!meta.KeepAlive || meta.AbandonProcessGroup) {
		return ManagementRecord{}, false
	}
	return ManagementRecord{
		Source:           "launchd",
		LaunchdLabel:     meta.Label,
		LaunchdDomain:    meta.Domain,
		LaunchdPlistPath: meta.PlistPath,
		LaunchdKeepAlive: meta.KeepAlive,
		LaunchdJobPID:    jobPID,
	}, true
}

func resolveLaunchdForPID(
	pid int,
	jobs map[int]string,
	ppids map[int]int,
	inspect func(label string, jobPID int) (launchdJobMetadata, bool),
) (ManagementRecord, bool) {
	if pid <= 1 || len(jobs) == 0 {
		return ManagementRecord{}, false
	}
	visited := map[int]bool{}
	current := pid
	for depth := 0; depth < 32 && current > 1 && !visited[current]; depth++ {
		visited[current] = true
		if label, exists := jobs[current]; exists {
			// GUI apps (Terminal, iTerm2, VS Code, T3 Code, etc.) appear under
			// application.* in launchctl list. Never attribute processes launched
			// inside a desktop app to a launchd LaunchAgent.
			if strings.HasPrefix(label, "application.") {
				return ManagementRecord{}, false
			}
			meta, ok := inspect(label, current)
			if !ok {
				return ManagementRecord{}, false
			}
			return launchdJobFromMetadata(meta, current, depth)
		}
		parent, hasParent := ppids[current]
		if !hasParent || parent <= 1 {
			break
		}
		current = parent
	}
	return ManagementRecord{}, false
}

func currentLaunchdDomains() []string {
	uid := os.Getuid()
	return []string{fmt.Sprintf("gui/%d", uid), fmt.Sprintf("user/%d", uid)}
}

func inspectLaunchdJobWithRunner(
	label string,
	domains []string,
	runPrint func(target string) string,
) (launchdJobMetadata, bool) {
	for _, domain := range domains {
		output := runPrint(domain + "/" + label)
		if meta, ok := parseLaunchctlPrint(label, domain, output); ok {
			return meta, true
		}
	}
	return launchdJobMetadata{}, false
}

func inspectLaunchdJob(label string, jobPID int, bypassCache bool) (launchdJobMetadata, bool) {
	now := time.Now()
	if !bypassCache {
		launchdPrintCache.Lock()
		if cached, exists := launchdPrintCache.entries[label]; exists && cached.jobPID == jobPID && now.Before(cached.expiresAt) {
			launchdPrintCache.Unlock()
			return cached.metadata, cached.valid
		}
		launchdPrintCache.Unlock()
	}
	meta, ok := inspectLaunchdJobWithRunner(label, currentLaunchdDomains(), func(target string) string {
		return runTextWithTimeout(750*time.Millisecond, "/bin/launchctl", "print", target)
	})
	launchdPrintCache.Lock()
	launchdPrintCache.entries[label] = cachedLaunchdPrint{
		jobPID:    jobPID,
		metadata:  meta,
		valid:     ok,
		expiresAt: now.Add(30 * time.Second),
	}
	launchdPrintCache.Unlock()
	return meta, ok
}

func launchdProcessSnapshot(pids []int, bypassCache bool) (map[int]string, map[int]int) {
	now := time.Now()
	if !bypassCache {
		launchdListCache.Lock()
		if now.Before(launchdListCache.expiresAt) {
			allKnown := true
			for _, pid := range pids {
				if pid > 1 {
					if _, known := launchdListCache.ppids[pid]; !known {
						allKnown = false
						break
					}
				}
			}
			if allKnown {
				jobs, ppids := launchdListCache.jobs, launchdListCache.ppids
				launchdListCache.Unlock()
				return jobs, ppids
			}
		}
		launchdListCache.Unlock()
	}

	var listOutput, psOutput string
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		listOutput = runTextWithTimeout(750*time.Millisecond, "/bin/launchctl", "list")
	}()
	go func() {
		defer wait.Done()
		psOutput = runTextWithTimeout(750*time.Millisecond, "/bin/ps", "-axo", "pid=,ppid=")
	}()
	wait.Wait()

	jobs := parseLaunchctlList(listOutput)
	ppids := parsePIDParentMap(psOutput)
	launchdListCache.Lock()
	launchdListCache.jobs = jobs
	launchdListCache.ppids = ppids
	launchdListCache.expiresAt = now.Add(10 * time.Second)
	launchdListCache.Unlock()
	return jobs, ppids
}

func launchdMetadataForPIDs(pids []int) map[int]ManagementRecord {
	if len(pids) == 0 {
		return map[int]ManagementRecord{}
	}
	jobs, ppids := launchdProcessSnapshot(pids, false)
	if len(jobs) == 0 {
		return map[int]ManagementRecord{}
	}
	result := make(map[int]ManagementRecord, len(pids))
	inspect := func(label string, jobPID int) (launchdJobMetadata, bool) {
		return inspectLaunchdJob(label, jobPID, false)
	}
	for _, pid := range pids {
		if record, ok := resolveLaunchdForPID(pid, jobs, ppids, inspect); ok {
			result[pid] = record
		}
	}
	return result
}

func launchdMetadataForPIDFresh(pid int, processes map[int]StopProcessRecord) (ManagementRecord, bool) {
	if pid <= 1 {
		return ManagementRecord{}, false
	}
	listOutput := runTextWithTimeout(750*time.Millisecond, "/bin/launchctl", "list")
	jobs := parseLaunchctlList(listOutput)
	if len(jobs) == 0 {
		return ManagementRecord{}, false
	}
	ppids := make(map[int]int, len(processes))
	for procPID, proc := range processes {
		if proc.ParentPID != nil {
			ppids[procPID] = *proc.ParentPID
		}
	}
	if len(ppids) == 0 {
		ppids = parsePIDParentMap(runTextWithTimeout(750*time.Millisecond, "/bin/ps", "-axo", "pid=,ppid="))
	}
	inspect := func(label string, jobPID int) (launchdJobMetadata, bool) {
		return inspectLaunchdJob(label, jobPID, true)
	}
	return resolveLaunchdForPID(pid, jobs, ppids, inspect)
}

func currentUserHomeDir() string {
	if current, err := user.LookupId(strconv.Itoa(os.Getuid())); err == nil && strings.TrimSpace(current.HomeDir) != "" {
		return current.HomeDir
	}
	home, _ := os.UserHomeDir()
	return home
}

func isCurrentUserLaunchAgent(management ManagementRecord, homeDir string, uid int) bool {
	if management.Source != "launchd" || uid < 0 {
		return false
	}
	label := strings.TrimSpace(management.LaunchdLabel)
	if label == "" || !launchdLabelPattern.MatchString(label) {
		return false
	}
	domain := strings.TrimSpace(management.LaunchdDomain)
	if domain != fmt.Sprintf("gui/%d", uid) && domain != fmt.Sprintf("user/%d", uid) {
		return false
	}
	home := filepath.Clean(strings.TrimSpace(homeDir))
	plistPath := strings.TrimSpace(management.LaunchdPlistPath)
	if home == "" || home == "/" || !filepath.IsAbs(home) || plistPath == "" || !filepath.IsAbs(plistPath) {
		return false
	}
	agentsDir := filepath.Clean(filepath.Join(home, "Library", "LaunchAgents"))
	cleanPlist := filepath.Clean(plistPath)
	rel, err := filepath.Rel(agentsDir, cleanPlist)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return false
	}
	return strings.HasSuffix(strings.ToLower(cleanPlist), ".plist")
}

// verifyUserLaunchAgentPlist enforces on-disk boundaries so symlinks or
// non-user-owned plists inside ~/Library/LaunchAgents cannot bypass the
// /Library/LaunchAgents or /System/Library/LaunchAgents restrictions.
func verifyUserLaunchAgentPlist(plistPath, homeDir string, uid int) bool {
	home := filepath.Clean(strings.TrimSpace(homeDir))
	if home == "" || home == "/" || !filepath.IsAbs(home) || uid < 0 {
		return false
	}
	agentsDir := filepath.Clean(filepath.Join(home, "Library", "LaunchAgents"))
	cleanPlist := filepath.Clean(strings.TrimSpace(plistPath))
	info, err := os.Lstat(cleanPlist)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != uid {
		return false
	}
	realAgentsDir, err := filepath.EvalSymlinks(agentsDir)
	if err != nil {
		return false
	}
	realPlist, err := filepath.EvalSymlinks(cleanPlist)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realAgentsDir, realPlist)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}

func launchdBootoutTarget(management ManagementRecord, homeDir string, uid int) (string, bool) {
	if !isCurrentUserLaunchAgent(management, homeDir, uid) {
		return "", false
	}
	return strings.TrimSpace(management.LaunchdDomain) + "/" + strings.TrimSpace(management.LaunchdLabel), true
}

func bootoutLaunchdService(target string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/launchctl", "bootout", target)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		return errLaunchdServiceNotFound
	}
	detail := strings.TrimSpace(string(output))
	if detail == "" {
		return err
	}
	if strings.Contains(strings.ToLower(detail), "could not find specified service") ||
		strings.Contains(strings.ToLower(detail), "no such process") {
		return errLaunchdServiceNotFound
	}
	return fmt.Errorf("%s", detail)
}

func suggestedLaunchdStopCommand(management ManagementRecord) string {
	if management.Source != "launchd" {
		return ""
	}
	plistPath := strings.TrimSpace(management.LaunchdPlistPath)
	if strings.HasPrefix(strings.ToLower(plistPath), "/system/") {
		return ""
	}
	label := strings.TrimSpace(management.LaunchdLabel)
	if label == "" || !launchdLabelPattern.MatchString(label) {
		return ""
	}
	if strings.HasPrefix(label, "homebrew.mxcl.") {
		formula := strings.TrimPrefix(label, "homebrew.mxcl.")
		if formula != "" && homebrewFormulaPattern.MatchString(formula) {
			return "brew services stop " + formula
		}
	}
	domain := strings.TrimSpace(management.LaunchdDomain)
	if domain == "" {
		domain = currentLaunchdDomain()
	}
	if !launchdDomainPattern.MatchString(domain) {
		return ""
	}
	return fmt.Sprintf("launchctl bootout %s/%s", domain, label)
}
