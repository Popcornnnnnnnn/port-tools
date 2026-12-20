package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var pageCommandHints = []string{
	"vite", "next dev", "next-server", "webpack-dev-server",
	"dsh web", "jupyter lab", "jupyter notebook", "streamlit run",
}

var serviceCommandHints = []string{
	"uvicorn", "gunicorn", "flask run", "django", "http.server",
}

var webCommandHints = append(append([]string{}, pageCommandHints...), serviceCommandHints...)

var applicationManifests = []string{"package.json", "pyproject.toml", "Cargo.toml", "go.mod", "Gemfile"}

// Tools that expose an API at "/" often serve their UI from a conventional
// subpath, so a JSON root response is not proof that the listener has no page.
var webUIPaths = []string{"/management.html", "/index.html", "/ui/", "/admin/", "/console"}

// A single unresponsive service must not stall a scan while those paths are tried.
const webUIPathBudget = 1500 * time.Millisecond

type cdpVersionResponse struct {
	Browser              string `json:"Browser"`
	ProtocolVersion      string `json:"Protocol-Version"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cachedObservation struct {
	observation ObservationRecord
	expiresAt   time.Time
	retryDelay  time.Duration
	settled     bool
	lastSeenAt  time.Time
}

const maxProbeBackoff = 5 * time.Minute

var observationCache = struct {
	sync.Mutex
	entries map[string]cachedObservation
}{entries: map[string]cachedObservation{}}

var dockerMetadataCache = struct {
	sync.Mutex
	ports     map[int]ManagementRecord
	expiresAt time.Time
}{ports: map[int]ManagementRecord{}}

type discoveredListener struct {
	PID         int
	ProcessName string
	UID         int
	Owner       string
	Address     string
	Port        int
	BindScope   string
}

func runText(name string, arguments ...string) string {
	return runTextWithTimeout(2*time.Second, name, arguments...)
}

func runTextWithTimeout(timeout time.Duration, name string, arguments ...string) string {
	contextValue, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(contextValue, name, arguments...)
	command.Stderr = io.Discard
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// runTextAllowPartial returns stdout when the command produced output before
// timing out, even if it exited non-zero (e.g. batched lsof when one PID exits).
func runTextAllowPartial(timeout time.Duration, name string, arguments ...string) string {
	return runTextWithEnvAllowPartial(timeout, nil, name, arguments...)
}

func runTextWithCleanLocaleAllowPartial(timeout time.Duration, name string, arguments ...string) string {
	baseEnv := os.Environ()
	cleanEnv := make([]string, 0, len(baseEnv)+2)
	for _, entry := range baseEnv {
		if key, _, ok := strings.Cut(entry, "="); ok {
			if key == "LANG" || strings.HasPrefix(key, "LC_") {
				continue
			}
		}
		cleanEnv = append(cleanEnv, entry)
	}
	cleanEnv = append(cleanEnv, "LC_ALL=C", "LANG=C")
	return runTextWithEnvAllowPartial(timeout, cleanEnv, name, arguments...)
}

func runTextWithEnvAllowPartial(timeout time.Duration, env []string, name string, arguments ...string) string {
	contextValue, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(contextValue, name, arguments...)
	if env != nil {
		command.Env = env
	}
	command.Stderr = io.Discard
	output, _ := command.Output()
	if contextValue.Err() != nil || len(output) == 0 {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func parseEndpoint(value string) (string, int, string, bool) {
	index := strings.LastIndex(value, ":")
	if index < 0 {
		return "", 0, "", false
	}
	address := value[:index]
	port, err := strconv.Atoi(value[index+1:])
	if err != nil || port < 1 || port > 65535 {
		return "", 0, "", false
	}
	address = strings.TrimSuffix(strings.TrimPrefix(address, "["), "]")
	scope := "interface"
	switch address {
	case "*", "0.0.0.0", "::":
		scope = "all-interfaces"
	case "127.0.0.1", "::1":
		scope = "loopback"
	}
	return address, port, scope, true
}

func discoverListeners() ([]discoveredListener, error) {
	output := runText("/usr/sbin/lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-FpcuLn")
	if output == "" {
		return nil, errors.New("lsof returned no listener inventory")
	}
	currentUID := os.Getuid()
	current := discoveredListener{}
	seen := map[string]bool{}
	listeners := []discoveredListener{}
	for _, line := range strings.Split(output, "\n") {
		if len(line) < 2 {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			current = discoveredListener{}
			current.PID, _ = strconv.Atoi(value)
		case 'c':
			current.ProcessName = value
		case 'u':
			current.UID, _ = strconv.Atoi(value)
		case 'L':
			current.Owner = value
		case 'n':
			if current.UID != currentUID {
				continue
			}
			address, port, scope, ok := parseEndpoint(value)
			if !ok {
				continue
			}
			key := fmt.Sprintf("%d:%s:%d", current.PID, address, port)
			if seen[key] {
				continue
			}
			seen[key] = true
			listener := current
			listener.Address = address
			listener.Port = port
			listener.BindScope = scope
			listeners = append(listeners, listener)
		}
	}
	return listeners, nil
}

func pointer[T any](value T) *T { return &value }

func projectCandidatesFromCommand(command, cwd string) map[string]*ProjectRecord {
	candidateProjects := map[string]*ProjectRecord{}
	for index, field := range strings.Fields(command) {
		// argv[0] is the interpreter/runtime, not project evidence. Homebrew and
		// other package managers may themselves live in Git repositories.
		if index == 0 {
			continue
		}
		candidate := strings.Trim(field, `"'`)
		if !filepath.IsAbs(candidate) && cwd != "" {
			candidate = filepath.Join(cwd, candidate)
		}
		info, err := os.Stat(candidate)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			candidate = filepath.Dir(candidate)
		}
		if found := findProject(candidate); found != nil {
			// A globally installed CLI can live inside Homebrew's own Git checkout.
			// That checkout describes the toolchain, not the app being served.
			if found.RemoteURL != nil && strings.EqualFold(strings.TrimSuffix(*found.RemoteURL, ".git"), "https://github.com/Homebrew/brew") {
				continue
			}
			candidateProjects[found.Root] = found
		}
	}
	return candidateProjects
}

var batchPSLinePattern = regexp.MustCompile(`^\s*(\d+)\s+(\d+)\s+(\S+\s+\S+\s+\d+\s+\d{2}:\d{2}:\d{2}\s+\d{4})\s*(.*)$`)

type rawProcessInfo struct {
	ParentPID *int
	Started   string
	Command   string
	CWD       string
}

func parseBatchPSOutput(output string) map[int]rawProcessInfo {
	result := map[int]rawProcessInfo{}
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		match := batchPSLinePattern.FindStringSubmatch(line)
		if len(match) != 5 {
			continue
		}
		pid, err := strconv.Atoi(match[1])
		if err != nil || pid <= 0 {
			continue
		}
		info := rawProcessInfo{
			Started: strings.Join(strings.Fields(match[3]), " "),
			Command: strings.TrimSpace(match[4]),
		}
		if ppid, ppidErr := strconv.Atoi(match[2]); ppidErr == nil {
			info.ParentPID = pointer(ppid)
		}
		result[pid] = info
	}
	return result
}

func parseBatchLsofCWDOutput(output string) map[int]string {
	result := map[int]string{}
	currentPID := 0
	inCWD := false
	for _, line := range strings.Split(output, "\n") {
		if len(line) < 2 {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			currentPID, _ = strconv.Atoi(value)
			inCWD = false
		case 'f':
			inCWD = value == "cwd"
		case 'n':
			if currentPID > 0 && inCWD && value != "" {
				result[currentPID] = value
			}
		}
	}
	return result
}

func batchProcessInfo(pids []int) map[int]rawProcessInfo {
	unique := make([]int, 0, len(pids))
	seen := make(map[int]bool, len(pids))
	for _, pid := range pids {
		if pid > 0 && !seen[pid] {
			seen[pid] = true
			unique = append(unique, pid)
		}
	}
	result := make(map[int]rawProcessInfo, len(unique))
	if len(unique) == 0 {
		return result
	}
	const chunkSize = 128
	for start := 0; start < len(unique); start += chunkSize {
		end := min(len(unique), start+chunkSize)
		pidStrings := make([]string, 0, end-start)
		for _, pid := range unique[start:end] {
			pidStrings = append(pidStrings, strconv.Itoa(pid))
		}
		csv := strings.Join(pidStrings, ",")

		var psOut, lsofOut string
		var wait sync.WaitGroup
		wait.Add(2)
		go func() {
			defer wait.Done()
			psOut = runTextWithCleanLocaleAllowPartial(2*time.Second, "/bin/ps", "-ww", "-p", csv, "-o", "pid=,ppid=,lstart=,command=")
		}()
		go func() {
			defer wait.Done()
			lsofOut = runTextAllowPartial(2*time.Second, "/usr/sbin/lsof", "-a", "-p", csv, "-d", "cwd", "-Fpn")
		}()
		wait.Wait()

		psInfo := parseBatchPSOutput(psOut)
		cwds := parseBatchLsofCWDOutput(lsofOut)
		for _, pid := range unique[start:end] {
			info := psInfo[pid]
			if cwd, ok := cwds[pid]; ok {
				info.CWD = cwd
			}
			result[pid] = info
		}
	}
	return result
}

func buildProcessMetadata(listener discoveredListener, info rawProcessInfo) (ProcessRecord, *ProjectRecord, *ApplicationRecord, string, []string) {
	process := ProcessRecord{PID: listener.PID}
	if listener.ProcessName != "" {
		process.Name = pointer(listener.ProcessName)
	}
	if listener.Owner != "" {
		process.Owner = pointer(listener.Owner)
	}
	if info.Command != "" {
		process.Command = pointer(info.Command)
	}
	if info.ParentPID != nil {
		process.ParentPID = pointer(*info.ParentPID)
	}
	if info.Started != "" {
		process.Started = pointer(info.Started)
	}
	if info.CWD != "" {
		process.CWD = pointer(info.CWD)
	}

	project := findProject(info.CWD)
	projectEvidence := ""
	projectCandidates := []string{}
	if project != nil {
		projectEvidence = "cwd"
	}
	if project == nil {
		candidateProjects := projectCandidatesFromCommand(info.Command, info.CWD)
		for root := range candidateProjects {
			projectCandidates = append(projectCandidates, root)
		}
		sort.Strings(projectCandidates)
		if len(projectCandidates) == 1 {
			project = candidateProjects[projectCandidates[0]]
			projectEvidence = "command-path"
		} else if len(projectCandidates) > 1 {
			projectEvidence = "ambiguous-command-path"
		}
	}
	var application *ApplicationRecord
	if project != nil {
		application = findApplication(info.CWD, info.Command, project.Root)
	}
	return process, project, application, projectEvidence, projectCandidates
}

func processMetadata(listener discoveredListener) (ProcessRecord, *ProjectRecord, *ApplicationRecord, string, []string) {
	info := batchProcessInfo([]int{listener.PID})[listener.PID]
	return buildProcessMetadata(listener, info)
}

func findDockerBinary() string {
	if dockerPath, err := exec.LookPath("docker"); err == nil {
		return dockerPath
	}
	for _, candidate := range []string{
		"/usr/local/bin/docker",
		"/opt/homebrew/bin/docker",
		"/Applications/Docker.app/Contents/Resources/bin/docker",
		"/Applications/OrbStack.app/Contents/MacOS/xbin/docker",
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate
		}
	}
	return ""
}

func dockerPortMetadata() map[int]ManagementRecord {
	now := time.Now()
	dockerMetadataCache.Lock()
	if now.Before(dockerMetadataCache.expiresAt) {
		cached := dockerMetadataCache.ports
		dockerMetadataCache.Unlock()
		return cached
	}
	dockerMetadataCache.Unlock()

	ports := dockerPortMetadataFresh()
	dockerMetadataCache.Lock()
	dockerMetadataCache.ports = ports
	dockerMetadataCache.expiresAt = now.Add(30 * time.Second)
	dockerMetadataCache.Unlock()
	return ports
}

func dockerPortMetadataFresh() map[int]ManagementRecord {
	dockerPath := findDockerBinary()
	if dockerPath == "" {
		return map[int]ManagementRecord{}
	}
	containerOutput := runTextWithTimeout(750*time.Millisecond, dockerPath, "ps", "-q")
	containerIDs := strings.Fields(containerOutput)
	if len(containerIDs) == 0 {
		return map[int]ManagementRecord{}
	}
	arguments := append([]string{"inspect"}, containerIDs...)
	contextValue, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	command := exec.CommandContext(contextValue, dockerPath, arguments...)
	command.Stderr = io.Discard
	output, err := command.Output()
	if err != nil {
		return map[int]ManagementRecord{}
	}
	var containers []struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Config struct {
			Image  string            `json:"Image"`
			Labels map[string]string `json:"Labels"`
		} `json:"Config"`
		NetworkSettings struct {
			Ports map[string][]struct {
				HostPort string `json:"HostPort"`
			} `json:"Ports"`
		} `json:"NetworkSettings"`
	}
	if err := json.Unmarshal(output, &containers); err != nil {
		return map[int]ManagementRecord{}
	}
	ports := map[int]ManagementRecord{}
	for _, container := range containers {
		safeLabels := map[string]string{}
		for _, key := range []string{
			"com.docker.compose.project",
			"com.docker.compose.project.working_dir",
			"com.docker.compose.service",
			"dev.port-tools.project-root",
		} {
			if value := container.Config.Labels[key]; value != "" {
				safeLabels[key] = value
			}
		}
		for containerPort, bindings := range container.NetworkSettings.Ports {
			for _, binding := range bindings {
				hostPort, err := strconv.Atoi(binding.HostPort)
				if err != nil {
					continue
				}
				containerID := container.ID
				if len(containerID) > 12 {
					containerID = containerID[:12]
				}
				ports[hostPort] = ManagementRecord{
					Source: "docker", ContainerID: containerID,
					ContainerName: strings.TrimPrefix(container.Name, "/"), Image: container.Config.Image,
					ContainerPort: containerPort, Labels: safeLabels,
				}
			}
		}
	}
	return ports
}

func resolveGitDirectory(root string) (string, bool) {
	dotGit := filepath.Join(root, ".git")
	info, err := os.Stat(dotGit)
	if err != nil {
		return "", false
	}
	if info.IsDir() {
		return dotGit, true
	}
	data, err := os.ReadFile(dotGit)
	if err != nil {
		return "", false
	}
	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, "gitdir:") {
		return "", false
	}
	path := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return filepath.Clean(path), true
}

func readTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func gitRemote(configPath string) string {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return ""
	}
	inOrigin := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "[") {
			inOrigin = line == `[remote "origin"]`
			continue
		}
		if inOrigin && strings.HasPrefix(line, "url") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				return sanitizeRemote(strings.TrimSpace(parts[1]))
			}
		}
	}
	return ""
}

func sanitizeRemote(value string) string {
	if separator := strings.Index(value, "://"); separator >= 0 {
		prefix := value[:separator+3]
		remainder := value[separator+3:]
		if at := strings.LastIndex(remainder, "@"); at >= 0 {
			remainder = remainder[at+1:]
		}
		return prefix + remainder
	}
	return value
}

func findProject(start string) *ProjectRecord {
	if start == "" {
		return nil
	}
	current, err := filepath.Abs(start)
	if err != nil {
		return nil
	}
	for {
		gitDirectory, ok := resolveGitDirectory(current)
		if ok {
			commonDirectory := gitDirectory
			if value := readTrimmed(filepath.Join(gitDirectory, "commondir")); value != "" {
				if !filepath.IsAbs(value) {
					value = filepath.Join(gitDirectory, value)
				}
				commonDirectory = filepath.Clean(value)
			}
			repositoryRoot := filepath.Dir(commonDirectory)
			repositoryName := filepath.Base(repositoryRoot)
			worktreeName := filepath.Base(current)
			isWorktree := filepath.Clean(gitDirectory) != filepath.Join(current, ".git")
			project := &ProjectRecord{
				Root:           current,
				Name:           repositoryName,
				RepositoryName: pointer(repositoryName),
				WorktreeName:   pointer(worktreeName),
				IsWorktree:     pointer(isWorktree),
			}
			head := readTrimmed(filepath.Join(gitDirectory, "HEAD"))
			if strings.HasPrefix(head, "ref: refs/heads/") {
				branch := strings.TrimPrefix(head, "ref: refs/heads/")
				project.Branch = pointer(branch)
			}
			if remote := gitRemote(filepath.Join(commonDirectory, "config")); remote != "" {
				project.RemoteURL = pointer(remote)
			}
			return project
		}
		parent := filepath.Dir(current)
		if parent == current {
			return nil
		}
		current = parent
	}
}

func pathWithin(path, root string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func findApplication(cwd, command, projectRoot string) *ApplicationRecord {
	candidates := []string{}
	if cwd != "" {
		candidates = append(candidates, cwd)
	}
	for _, field := range strings.Fields(command) {
		candidate := strings.Trim(field, `"'`)
		if !filepath.IsAbs(candidate) && cwd != "" {
			candidate = filepath.Join(cwd, candidate)
		}
		if info, err := os.Stat(candidate); err == nil {
			if !info.IsDir() {
				candidate = filepath.Dir(candidate)
			}
			if !strings.Contains(candidate, string(filepath.Separator)+"node_modules"+string(filepath.Separator)) {
				candidates = append(candidates, candidate)
			}
		}
	}
	var best *ApplicationRecord
	for _, candidate := range candidates {
		current, err := filepath.Abs(candidate)
		if err != nil || !pathWithin(current, projectRoot) {
			continue
		}
		for pathWithin(current, projectRoot) {
			for _, manifest := range applicationManifests {
				manifestPath := filepath.Join(current, manifest)
				if info, err := os.Stat(manifestPath); err == nil && !info.IsDir() {
					name := filepath.Base(current)
					if manifest == "package.json" {
						var packageFile struct {
							Name string `json:"name"`
						}
						if data, err := os.ReadFile(manifestPath); err == nil && json.Unmarshal(data, &packageFile) == nil && packageFile.Name != "" {
							name = packageFile.Name
						}
					}
					relative, _ := filepath.Rel(projectRoot, current)
					if relative == "" {
						relative = "."
					}
					candidateRecord := &ApplicationRecord{Root: current, RelativePath: relative, Name: name, Manifest: manifest}
					if best == nil || len(candidateRecord.Root) > len(best.Root) {
						best = candidateRecord
					}
					break
				}
			}
			if current == projectRoot {
				break
			}
			current = filepath.Dir(current)
		}
	}
	return best
}

func stableServiceID(listener discoveredListener) string {
	identity := fmt.Sprintf("%d:%s:%d", listener.PID, listener.Address, listener.Port)
	digest := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(digest[:])[:12]
}

func normalizedCommandIdentity(process ProcessRecord, project *ProjectRecord, application *ApplicationRecord) string {
	command := strings.Fields(valueOrEmpty(process.Command))
	parts := []string{strings.ToLower(filepath.Base(valueOrEmpty(process.Name)))}
	for index, field := range command {
		candidate := strings.Trim(field, `"'`)
		if index == 0 {
			parts = append(parts, strings.ToLower(filepath.Base(candidate)))
			continue
		}
		if strings.HasPrefix(candidate, "-") {
			continue
		}
		if _, err := strconv.Atoi(candidate); err == nil {
			continue
		}
		if !filepath.IsAbs(candidate) && process.CWD != nil && *process.CWD != "" {
			candidate = filepath.Join(*process.CWD, candidate)
		}
		if project != nil && pathWithin(candidate, project.Root) {
			relative, _ := filepath.Rel(project.Root, candidate)
			parts = append(parts, filepath.ToSlash(relative))
			continue
		}
		if application != nil && pathWithin(candidate, application.Root) {
			relative, _ := filepath.Rel(application.Root, candidate)
			parts = append(parts, filepath.ToSlash(relative))
			continue
		}
		if filepath.IsAbs(candidate) {
			continue
		}
		if strings.Contains(candidate, "/") || strings.Contains(candidate, ".") {
			parts = append(parts, filepath.Base(candidate))
		}
	}
	return strings.Join(parts, "|")
}

func stableLogicalID(listener discoveredListener, process ProcessRecord, project *ProjectRecord, application *ApplicationRecord, management ManagementRecord) string {
	projectRoot := ""
	applicationRoot := ""
	if project != nil {
		projectRoot = project.Root
	}
	if application != nil {
		applicationRoot = application.Root
	}
	// Keep logical IDs backward-compatible when an existing process gains
	// launchd attribution so saved routes and preferences stay attached.
	source := management.Source
	if source == "launchd" {
		source = "unmanaged"
	}
	identity := strings.Join([]string{
		source,
		management.ContainerName,
		management.ContainerPort,
		projectRoot,
		applicationRoot,
		normalizedCommandIdentity(process, project, application),
	}, "\x00")
	if projectRoot == "" && applicationRoot == "" && management.ContainerName == "" {
		identity += fmt.Sprintf("\x00unattributed-port:%d", listener.Port)
	}
	digest := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(digest[:])[:16]
}

func stringContainsAny(value string, needles []string) (string, bool) {
	lower := strings.ToLower(value)
	for _, needle := range needles {
		if strings.Contains(lower, needle) {
			return needle, true
		}
	}
	return "", false
}

func pageCommandHint(command string) (string, bool) {
	if hint, ok := stringContainsAny(command, pageCommandHints); ok {
		return hint, true
	}
	normalized := " " + strings.Join(strings.Fields(strings.ToLower(command)), " ") + " "
	if strings.Contains(normalized, " web ") && strings.Contains(normalized, " --no-open ") {
		return "web --no-open", true
	}
	return "", false
}

func newProbeClient() *http.Client {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 350 * time.Millisecond}).DialContext,
		TLSHandshakeTimeout:   500 * time.Millisecond,
		ResponseHeaderTimeout: 900 * time.Millisecond,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // Classification probe only; no response body is persisted.
			ServerName:         "localhost",
			MinVersion:         tls.VersionTLS12,
		},
		DisableKeepAlives: true,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   900 * time.Millisecond,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func listenerDialHost(address string) string {
	switch address {
	case "", "*", "0.0.0.0":
		return "127.0.0.1"
	case "::":
		return "::1"
	default:
		return address
	}
}

func listenerHost(listener discoveredListener) string {
	host := listenerDialHost(listener.Address)
	if strings.Contains(host, ":") {
		return "[" + host + "]"
	}
	return host
}

func probeURL(listener discoveredListener, scheme string) (*HTTPRecord, []byte, error) {
	return probePath(listener, scheme, "/")
}

func probePath(listener discoveredListener, scheme, path string) (*HTTPRecord, []byte, error) {
	client := newProbeClient()
	defer client.CloseIdleConnections()
	host := listenerHost(listener)
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s://%s:%d%s", scheme, host, listener.Port, path), nil)
	request.Header.Set("User-Agent", "port-tools-core/"+version)
	request.Header.Set("Accept", "text/html,*/*;q=0.1")
	response, err := client.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 65536))
	if err != nil {
		return nil, nil, err
	}
	status := response.StatusCode
	contentType := response.Header.Get("Content-Type")
	server := response.Header.Get("Server")
	record := &HTTPRecord{Status: &status, BytesRead: len(body)}
	if contentType != "" {
		record.ContentType = &contentType
	}
	if server != "" {
		record.Server = &server
	}
	if title := extractHTMLTitle(body); title != "" {
		record.Title = &title
	}
	return record, body, nil
}

func extractHTMLTitle(body []byte) string {
	s := string(body)
	n := len(s)
	i := 0
	svgDepth := 0
	mathDepth := 0
	templateDepth := 0
	noscriptDepth := 0

	for i < n {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			return ""
		}
		pos := i + lt

		if strings.HasPrefix(s[pos:], "<!--") {
			end := findHTMLCommentEnd(s, pos)
			if end < 0 {
				return ""
			}
			i = end
			continue
		}

		if pos+1 < n && (s[pos+1] == '!' || s[pos+1] == '?') {
			if hasASCIIPrefixFold(s[pos:], "<![cdata[") {
				end := strings.Index(s[pos+9:], "]]>")
				if end < 0 {
					return ""
				}
				i = pos + 9 + end + 3
				continue
			}
			gt := strings.IndexByte(s[pos+2:], '>')
			if gt < 0 {
				return ""
			}
			i = pos + 2 + gt + 1
			continue
		}

		j := pos + 1
		closing := false
		if j < n && s[j] == '/' {
			closing = true
			j++
		}
		nameStart := j
		for j < n && isHTMLTagNameChar(s[j]) {
			j++
		}
		if j == nameStart {
			i = pos + 1
			continue
		}
		if j < n && !isHTMLSpace(s[j]) && s[j] != '>' && s[j] != '/' {
			i = pos + 1
			continue
		}
		tagName := asciiLowerString(s[nameStart:j])

		tagEnd, selfClosing := findHTMLTagEnd(s, j)
		if tagEnd < 0 {
			return ""
		}
		afterTag := tagEnd + 1

		// Skip raw-text / RCDATA blocks so literal "<title>" inside scripts, styles, textareas, etc. cannot masquerade as the page title.
		if !closing {
			switch tagName {
			case "plaintext":
				return ""
			case "script", "style", "textarea", "iframe", "xmp", "noembed", "noframes":
				_, nextPos := findHTMLClosingTagBounds(s, afterTag, tagName)
				if nextPos < 0 {
					return ""
				}
				i = nextPos
				continue
			}
		}

		switch tagName {
		case "svg":
			if closing {
				if svgDepth > 0 {
					svgDepth--
				}
			} else if !selfClosing {
				svgDepth++
			}
			i = afterTag
			continue
		case "math":
			if closing {
				if mathDepth > 0 {
					mathDepth--
				}
			} else if !selfClosing {
				mathDepth++
			}
			i = afterTag
			continue
		case "template":
			if closing {
				if templateDepth > 0 {
					templateDepth--
				}
			} else {
				templateDepth++
			}
			i = afterTag
			continue
		case "noscript":
			if closing {
				if noscriptDepth > 0 {
					noscriptDepth--
				}
			} else {
				noscriptDepth++
			}
			i = afterTag
			continue
		}

		if !closing && svgDepth == 0 && mathDepth == 0 && templateDepth == 0 && noscriptDepth == 0 && tagName == "title" {
			contentEnd, nextPos := findHTMLClosingTagBounds(s, afterTag, "title")
			if contentEnd < 0 {
				return ""
			}
			title := strings.Join(strings.Fields(html.UnescapeString(s[afterTag:contentEnd])), " ")
			if title != "" {
				return title
			}
			i = nextPos
			continue
		}

		i = afterTag
	}
	return ""
}

func findHTMLCommentEnd(s string, pos int) int {
	// pos points at "<!--". Handle HTML5 abrupt closers <!--> and <!---> as well as --> and --!>.
	start := pos + 4
	if start >= len(s) {
		return -1
	}
	if s[start] == '>' {
		return start + 1
	}
	if strings.HasPrefix(s[start:], "->") {
		return start + 2
	}
	for k := start; k+2 < len(s); k++ {
		if s[k] == '-' && s[k+1] == '-' {
			if s[k+2] == '>' {
				return k + 3
			}
			if s[k+2] == '!' && k+3 < len(s) && s[k+3] == '>' {
				return k + 4
			}
		}
	}
	return -1
}

func isHTMLTagNameChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-'
}

func isHTMLSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func asciiLowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func asciiLowerString(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		b[i] = asciiLowerByte(s[i])
	}
	return string(b)
}

func hasASCIIPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if asciiLowerByte(s[i]) != asciiLowerByte(prefix[i]) {
			return false
		}
	}
	return true
}

func findHTMLTagEnd(s string, start int) (int, bool) {
	var quote byte
	var lastNonSpace byte
	for k := start; k < len(s); k++ {
		c := s[k]
		if quote != 0 {
			if c == quote {
				quote = 0
				lastNonSpace = c
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '>' {
			return k, lastNonSpace == '/'
		}
		if !isHTMLSpace(c) {
			lastNonSpace = c
		}
	}
	return -1, false
}

func findHTMLClosingTagBounds(s string, start int, tagName string) (contentEnd int, nextPos int) {
	i := start
	for i < len(s) {
		rel := strings.Index(s[i:], "</")
		if rel < 0 {
			return -1, -1
		}
		pos := i + rel
		afterName := pos + 2 + len(tagName)
		if afterName <= len(s) && hasASCIIPrefixFold(s[pos+2:], tagName) {
			if afterName == len(s) || isHTMLSpace(s[afterName]) || s[afterName] == '>' || s[afterName] == '/' {
				gt := strings.IndexByte(s[afterName:], '>')
				if gt < 0 {
					return -1, -1
				}
				return pos, afterName + gt + 1
			}
		}
		i = pos + 2
	}
	return -1, -1
}

func htmlPage(response *HTTPRecord) bool {
	if response == nil || response.Status == nil || *response.Status != http.StatusOK {
		return false
	}
	if response.Title == nil || strings.TrimSpace(*response.Title) == "" {
		return false
	}
	return strings.Contains(strings.ToLower(valueOrEmpty(response.ContentType)), "html")
}

// An API-only root response can still belong to a tool that ships a Web UI at a
// conventional subpath, so look for a real page before calling the listener a service.
func webUIPage(listener discoveredListener, scheme string, root *HTTPRecord, rootBody []byte) (*HTTPRecord, []byte, string) {
	if root == nil || root.Status == nil || *root.Status < 200 || *root.Status >= 300 {
		return root, rootBody, ""
	}
	if strings.Contains(strings.ToLower(valueOrEmpty(root.ContentType)), "html") {
		return root, rootBody, ""
	}
	started := time.Now()
	for _, path := range webUIPaths {
		if time.Since(started) > webUIPathBudget {
			break
		}
		response, body, err := probePath(listener, scheme, path)
		if err != nil || !htmlPage(response) {
			continue
		}
		response.Path = path
		return response, body, path
	}
	return root, rootBody, ""
}

func commandUsesDebuggingPort(command string, port int) bool {
	fields := strings.Fields(command)
	for index, rawField := range fields {
		field := strings.Trim(rawField, `"'`)
		if strings.HasPrefix(field, "--remote-debugging-port=") {
			value := strings.TrimPrefix(field, "--remote-debugging-port=")
			parsed, err := strconv.Atoi(value)
			return err == nil && parsed == port
		}
		if field == "--remote-debugging-port" && index+1 < len(fields) {
			value := strings.Trim(fields[index+1], `"'`)
			parsed, err := strconv.Atoi(value)
			return err == nil && parsed == port
		}
	}
	return false
}

func isCDPCandidate(listener discoveredListener, process ProcessRecord, response *HTTPRecord) bool {
	command := valueOrEmpty(process.Command)
	if commandUsesDebuggingPort(command, listener.Port) {
		return true
	}
	if response == nil || response.BytesRead != 0 {
		return false
	}
	processIdentity := strings.ToLower(strings.Join([]string{valueOrEmpty(process.Name), command}, " "))
	return strings.Contains(processIdentity, "google chrome") ||
		strings.Contains(processIdentity, "chromium") ||
		strings.Contains(processIdentity, "electron")
}

func probeCDP(listener discoveredListener) (*CDPRecord, error) {
	client := newProbeClient()
	defer client.CloseIdleConnections()
	host := listenerHost(listener)
	getJSON := func(path string, destination any) error {
		request, _ := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			fmt.Sprintf("http://%s:%d%s", host, listener.Port, path),
			nil,
		)
		request.Header.Set("User-Agent", "port-tools-core/"+version)
		request.Header.Set("Accept", "application/json")
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("CDP endpoint %s returned HTTP %d", path, response.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 65536))
		if err != nil {
			return err
		}
		return json.Unmarshal(body, destination)
	}

	var versionResponse cdpVersionResponse
	if err := getJSON("/json/version", &versionResponse); err != nil {
		return nil, err
	}
	if versionResponse.Browser == "" || versionResponse.ProtocolVersion == "" || versionResponse.WebSocketDebuggerURL == "" {
		return nil, errors.New("CDP version response is missing required identity fields")
	}
	debuggerURL, err := url.Parse(versionResponse.WebSocketDebuggerURL)
	if err != nil || (debuggerURL.Scheme != "ws" && debuggerURL.Scheme != "wss") {
		return nil, errors.New("CDP debugger URL is invalid")
	}
	debuggerPort, err := strconv.Atoi(debuggerURL.Port())
	if err != nil || debuggerPort != listener.Port {
		return nil, errors.New("CDP debugger URL does not match the listener")
	}
	switch debuggerURL.Hostname() {
	case "127.0.0.1", "::1", "localhost":
	default:
		return nil, errors.New("CDP debugger URL is not loopback")
	}

	var targets []json.RawMessage
	if err := getJSON("/json/list", &targets); err != nil {
		return nil, err
	}
	return &CDPRecord{
		Browser:              versionResponse.Browser,
		ProtocolVersion:      versionResponse.ProtocolVersion,
		WebSocketDebuggerURL: versionResponse.WebSocketDebuggerURL,
		TargetCount:          len(targets),
	}, nil
}

func rawProbe(listener discoveredListener) ([]byte, error) {
	host := listenerDialHost(listener.Address)
	connection, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(listener.Port)), 350*time.Millisecond)
	if err != nil {
		return nil, err
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(500 * time.Millisecond)); err != nil {
		return nil, err
	}
	request := fmt.Sprintf(
		"GET / HTTP/1.1\r\nHost: localhost:%d\r\nUser-Agent: port-tools-core/%s\r\nAccept: text/html,*/*;q=0.1\r\nConnection: close\r\n\r\n",
		listener.Port,
		version,
	)
	if _, err := io.WriteString(connection, request); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(connection, 4096))
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() && len(data) > 0 {
		return data, nil
	}
	return data, err
}

func redisResponse(data []byte) bool {
	lower := strings.ToLower(string(data))
	return (bytesHasAnyPrefix(data, "-ERR", "-DENIED") &&
		(strings.Contains(lower, "unknown command") ||
			strings.Contains(lower, "wrong number of arguments") ||
			strings.Contains(lower, "redis"))) || strings.HasPrefix(string(data), "+PONG")
}

func redisCandidate(process ProcessRecord, management ManagementRecord) bool {
	identity := strings.ToLower(
		valueOrEmpty(process.Name) + " " + valueOrEmpty(process.Command) + " " +
			management.ContainerName + " " + management.Image,
	)
	return strings.Contains(identity, "redis")
}

func redisProbe(listener discoveredListener) ([]byte, error) {
	host := listenerDialHost(listener.Address)
	connection, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(listener.Port)), 350*time.Millisecond)
	if err != nil {
		return nil, err
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(500 * time.Millisecond)); err != nil {
		return nil, err
	}
	if _, err := connection.Write([]byte("*1\r\n$4\r\nPING\r\n")); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(connection, 4096))
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() && len(data) > 0 {
		return data, nil
	}
	return data, err
}

func bytesHasAnyPrefix(data []byte, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(string(data), prefix) {
			return true
		}
	}
	return false
}

func detectFramework(command string, body []byte) *string {
	lowerCommand := strings.ToLower(command)
	lowerBody := strings.ToLower(string(body))
	var framework string
	switch {
	case strings.Contains(lowerBody, "/@vite/client") || strings.Contains(lowerCommand, "vite"):
		framework = "vite"
	case strings.Contains(lowerBody, "/_next/") || strings.Contains(lowerCommand, "next dev") || strings.Contains(lowerCommand, "next-server"):
		framework = "next"
	case strings.Contains(lowerCommand, "uvicorn"):
		framework = "fastapi"
	default:
		return nil
	}
	return &framework
}

func apiDocumentationUI(response *HTTPRecord, body []byte) string {
	if response == nil || response.Title == nil {
		return ""
	}
	title := strings.ToLower(*response.Title)
	markup := strings.ToLower(string(body))
	if strings.Contains(title, "swagger ui") &&
		strings.Contains(markup, `id="swagger-ui"`) &&
		strings.Contains(markup, "swaggeruibundle") {
		return "swagger-ui"
	}
	return ""
}

func protectedPageCommandHint(response *HTTPRecord, command string) string {
	if response == nil || response.Status == nil || (*response.Status != http.StatusUnauthorized && *response.Status != http.StatusForbidden) {
		return ""
	}
	if hint, ok := pageCommandHint(command); ok {
		return hint
	}
	return ""
}

func presentationRole(response *HTTPRecord, framework *string, body []byte, command string) string {
	if response == nil || response.Status == nil {
		return "service"
	}
	status := *response.Status
	if status >= 300 && status < 400 {
		return "page"
	}
	if protectedPageCommandHint(response, command) != "" {
		return "page"
	}
	if status < 200 || status >= 300 {
		return "service"
	}
	if apiDocumentationUI(response, body) != "" {
		return "service"
	}
	if response.Title != nil || framework != nil {
		return "page"
	}
	if response.BytesRead == 0 {
		return "service"
	}
	if response.ContentType != nil {
		contentType := strings.ToLower(*response.ContentType)
		if strings.Contains(contentType, "text/html") || strings.Contains(contentType, "application/xhtml+xml") {
			return "page"
		}
	}
	return "service"
}

func suspectedRole(hint string) string {
	for _, pageHint := range pageCommandHints {
		if hint == pageHint {
			return "page"
		}
	}
	return "service"
}

func observe(listener discoveredListener, process ProcessRecord, management ManagementRecord) ObservationRecord {
	command := ""
	if process.Command != nil {
		command = *process.Command
	}
	if response, body, err := probeURL(listener, "http"); err == nil {
		if isCDPCandidate(listener, process, response) {
			if cdp, cdpError := probeCDP(listener); cdpError == nil {
				return ObservationRecord{
					Classification: "confirmed-web",
					Protocol:       "cdp",
					Role:           "service",
					Confidence:     1,
					HTTP:           response,
					CDP:            cdp,
					Evidence: []EvidenceRecord{
						{Kind: "valid-http-response", Value: *response.Status},
						{Kind: "cdp-version-endpoint", Value: cdp.Browser},
						{Kind: "cdp-target-count", Value: cdp.TargetCount},
					},
				}
			}
		}
		response, body, pagePath := webUIPage(listener, "http", response, body)
		framework := detectFramework(command, body)
		evidence := []EvidenceRecord{{Kind: "valid-http-response", Value: *response.Status}}
		if pagePath != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "web-ui-path", Value: pagePath})
		}
		if response.BytesRead == 0 {
			evidence = append(evidence, EvidenceRecord{Kind: "empty-http-response", Value: true})
		}
		if framework != nil {
			evidence = append(evidence, EvidenceRecord{Kind: "framework-marker", Value: *framework})
		}
		if documentationUI := apiDocumentationUI(response, body); documentationUI != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "api-documentation-ui", Value: documentationUI})
		}
		if protectedHint := protectedPageCommandHint(response, command); protectedHint != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "protected-page-command", Value: protectedHint})
		}
		return ObservationRecord{Classification: "confirmed-web", Protocol: "http", Role: presentationRole(response, framework, body, command), Confidence: 1, Framework: framework, HTTP: response, Evidence: evidence}
	}
	if response, body, err := probeURL(listener, "https"); err == nil {
		response, body, pagePath := webUIPage(listener, "https", response, body)
		framework := detectFramework(command, body)
		evidence := []EvidenceRecord{{Kind: "tls-handshake", Value: "succeeded"}, {Kind: "valid-http-response", Value: *response.Status}}
		if pagePath != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "web-ui-path", Value: pagePath})
		}
		if framework != nil {
			evidence = append(evidence, EvidenceRecord{Kind: "framework-marker", Value: *framework})
		}
		if documentationUI := apiDocumentationUI(response, body); documentationUI != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "api-documentation-ui", Value: documentationUI})
		}
		if protectedHint := protectedPageCommandHint(response, command); protectedHint != "" {
			evidence = append(evidence, EvidenceRecord{Kind: "protected-page-command", Value: protectedHint})
		}
		return ObservationRecord{Classification: "confirmed-web", Protocol: "https", Role: presentationRole(response, framework, body, command), Confidence: 1, Framework: framework, HTTP: response, Evidence: evidence}
	}
	data, _ := rawProbe(listener)
	if redisResponse(data) {
		return ObservationRecord{Classification: "non-web", Protocol: "redis", Role: "service", Confidence: 0.99, Evidence: []EvidenceRecord{{Kind: "redis-response", Value: string(data[:min(len(data), 96)])}}}
	}
	if redisCandidate(process, management) {
		if redisData, err := redisProbe(listener); err == nil && redisResponse(redisData) {
			return ObservationRecord{Classification: "non-web", Protocol: "redis", Role: "service", Confidence: 0.99, Evidence: []EvidenceRecord{{Kind: "redis-response", Value: string(redisData[:min(len(redisData), 96)])}}}
		}
	}
	if len(data) > 0 {
		return ObservationRecord{Classification: "non-web", Protocol: "tcp", Role: "service", Confidence: 0.9, Evidence: []EvidenceRecord{{Kind: "invalid-http-response", Value: string(data[:min(len(data), 48)])}}}
	}
	if hint, ok := pageCommandHint(command); ok {
		return ObservationRecord{Classification: "suspected-web", Protocol: "unknown", Role: "page", Confidence: 0.55, Evidence: []EvidenceRecord{{Kind: "command-hint", Value: hint}, {Kind: "probe-failed", Value: "no valid HTTP response"}}}
	}
	if hint, ok := stringContainsAny(command, webCommandHints); ok {
		return ObservationRecord{Classification: "suspected-web", Protocol: "unknown", Role: suspectedRole(hint), Confidence: 0.55, Evidence: []EvidenceRecord{{Kind: "command-hint", Value: hint}, {Kind: "probe-failed", Value: "no valid HTTP response"}}}
	}
	return ObservationRecord{Classification: "unknown", Protocol: "tcp", Role: "service", Confidence: 0.2, Evidence: []EvidenceRecord{{Kind: "no-valid-http-response", Value: "no response"}}}
}

// Scheduling evidence only: neither a JSON error nor a failed probe proves
// that a listener is API-only. Pages and recognized application protocols keep
// their existing discovery schedule.
func shouldBackoffProbe(observation ObservationRecord) bool {
	if observation.HTTP == nil {
		return observation.Classification == "unknown" || observation.Classification == "suspected-web" ||
			(observation.Classification == "non-web" && observation.Protocol == "tcp")
	}
	response := observation.HTTP
	if observation.Role == "page" || response.Status == nil {
		return false
	}
	if *response.Status == http.StatusNotImplemented {
		return true
	}
	if (*response.Status >= 200 && *response.Status < 300) ||
		strings.TrimSpace(valueOrEmpty(response.Title)) != "" {
		return false
	}
	contentType, _, err := mime.ParseMediaType(valueOrEmpty(response.ContentType))
	return err == nil && (contentType == "application/json" || strings.HasSuffix(contentType, "+json"))
}

func isYoungProcess(process ProcessRecord, now time.Time) bool {
	started, hasStart := parseProcessStarted(process.Started)
	return hasStart && now.Sub(started) >= 0 && now.Sub(started) < 30*time.Second
}

func listenerCacheKey(listener discoveredListener, process ProcessRecord, management ManagementRecord) string {
	return strings.Join([]string{
		strconv.Itoa(listener.PID), listener.Address, strconv.Itoa(listener.Port),
		valueOrEmpty(process.Started), valueOrEmpty(process.Command),
		management.Source, management.ContainerID, management.ContainerPort, management.LaunchdLabel,
	}, "\x00")
}

// Settled observations have already established a stable protocol/role for this
// listener identity and do not need periodic HTTP re-probing while the same
// process holds the listener. CDP stays periodic so TargetCount remains current.
func isSettledObservation(observation ObservationRecord, process ProcessRecord, now time.Time) bool {
	if observation.Protocol == "cdp" || shouldBackoffProbe(observation) {
		return false
	}
	if observation.Classification == "non-web" && observation.Protocol == "redis" {
		return true
	}
	if observation.HTTP == nil || observation.HTTP.Status == nil {
		return false
	}
	status := *observation.HTTP.Status
	if status >= 500 {
		return false
	}
	// Give brand-new processes (<30s) returning an untitled non-page 4xx one
	// retry in case routes are still mounting during startup.
	if status >= 400 && observation.Role != "page" &&
		strings.TrimSpace(valueOrEmpty(observation.HTTP.Title)) == "" &&
		isYoungProcess(process, now) {
		return false
	}
	return true
}

func nextCachedObservation(observation ObservationRecord, process ProcessRecord, previous cachedObservation, now time.Time) cachedObservation {
	if isSettledObservation(observation, process, now) {
		return cachedObservation{observation: observation, settled: true}
	}
	cacheDuration := 30 * time.Second
	if observation.Classification == "suspected-web" ||
		(observation.Classification == "unknown" && isYoungProcess(process, now)) ||
		(observation.HTTP != nil && observation.HTTP.Status != nil && *observation.HTTP.Status >= 500 && *observation.HTTP.Status != http.StatusNotImplemented) {
		cacheDuration = 3 * time.Second
	}
	entry := cachedObservation{observation: observation}
	if shouldBackoffProbe(observation) {
		// Preserve the first retry for starting services. Consecutive failures
		// then wait 1, 2, 4, and at most 5 minutes, until recovery or identity change.
		if previous.retryDelay > 0 {
			cacheDuration = min(maxProbeBackoff, max(time.Minute, previous.retryDelay*2))
		}
		entry.retryDelay = cacheDuration
	}
	entry.expiresAt = now.Add(cacheDuration)
	return entry
}

func observeCached(listener discoveredListener, process ProcessRecord, management ManagementRecord) ObservationRecord {
	return observeWithPolicy(listener, process, management, false)
}

func observeWithPolicy(listener discoveredListener, process ProcessRecord, management ManagementRecord, force bool) ObservationRecord {
	cacheKey := listenerCacheKey(listener, process, management)
	now := time.Now()
	observationCache.Lock()
	previous, exists := observationCache.entries[cacheKey]
	if !force && exists && (previous.settled || now.Before(previous.expiresAt)) {
		previous.lastSeenAt = now
		observationCache.entries[cacheKey] = previous
		observationCache.Unlock()
		return previous.observation
	}
	for key, cached := range observationCache.entries {
		if !cached.settled && now.After(cached.expiresAt.Add(2*time.Minute)) {
			delete(observationCache.entries, key)
			if key == cacheKey {
				previous = cachedObservation{}
			}
		}
	}
	observationCache.Unlock()

	observation := observe(listener, process, management)
	observation.ProbedAt = now.UTC().Format(time.RFC3339Nano)
	completedAt := time.Now()
	entry := nextCachedObservation(observation, process, previous, completedAt)
	entry.lastSeenAt = completedAt
	observationCache.Lock()
	observationCache.entries[cacheKey] = entry
	observationCache.Unlock()
	return observation
}

func pruneObservationCache(activeKeys map[string]struct{}, scanStartedAt time.Time) {
	observationCache.Lock()
	defer observationCache.Unlock()
	for key, cached := range observationCache.entries {
		if _, active := activeKeys[key]; active {
			continue
		}
		if cached.lastSeenAt.Before(scanStartedAt) && (cached.settled || scanStartedAt.After(cached.expiresAt.Add(2*time.Minute))) {
			delete(observationCache.entries, key)
		}
	}
}

func classifyRelevance(process ProcessRecord, project *ProjectRecord, management ManagementRecord) RelevanceRecord {
	if management.Source == "docker" {
		return RelevanceRecord{Category: "developer-container", DeveloperRelevant: true, Confidence: 0.9, Evidence: []EvidenceRecord{{Kind: "docker-published-port", Value: management.ContainerName}}}
	}
	if project != nil {
		return RelevanceRecord{Category: "developer-project", DeveloperRelevant: true, Confidence: 0.95, Evidence: []EvidenceRecord{{Kind: "git-project", Value: project.Root}}}
	}
	command := ""
	if process.Command != nil {
		command = *process.Command
	}
	if hint, ok := pageCommandHint(command); ok {
		return RelevanceRecord{Category: "developer-tool", DeveloperRelevant: true, Confidence: 0.7, Evidence: []EvidenceRecord{{Kind: "command-hint", Value: hint}}}
	}
	if hint, ok := stringContainsAny(command, webCommandHints); ok {
		return RelevanceRecord{Category: "developer-tool", DeveloperRelevant: true, Confidence: 0.7, Evidence: []EvidenceRecord{{Kind: "command-hint", Value: hint}}}
	}
	return RelevanceRecord{Category: "unattributed-web-endpoint", DeveloperRelevant: false, Confidence: 0.6, Evidence: []EvidenceRecord{{Kind: "no-project-or-framework-evidence", Value: true}}}
}

type resolvedProcessMetadata struct {
	process           ProcessRecord
	project           *ProjectRecord
	application       *ApplicationRecord
	projectEvidence   string
	projectCandidates []string
}

type probeTarget struct {
	ID        string `json:"-"`
	Started   string `json:"started"`
	LogicalID string `json:"logicalId"`
}

func (target *probeTarget) matches(id, logicalID string, process ProcessRecord) bool {
	return target != nil && target.ID == id && target.LogicalID == logicalID &&
		target.Started != "" && target.Started == valueOrEmpty(process.Started)
}

func scanServices() (ScanDocument, error) {
	return scanServicesWithProbe(nil)
}

func scanServicesWithProbe(target *probeTarget) (ScanDocument, error) {
	listeners, err := discoverListeners()
	if err != nil {
		return ScanDocument{}, err
	}
	selfPID := os.Getpid()
	uniquePIDs := make([]int, 0, len(listeners))
	firstListenerByPID := make(map[int]discoveredListener, len(listeners))
	for _, listener := range listeners {
		if listener.PID == selfPID || listener.PID <= 0 {
			continue
		}
		if _, seen := firstListenerByPID[listener.PID]; !seen {
			firstListenerByPID[listener.PID] = listener
			uniquePIDs = append(uniquePIDs, listener.PID)
		}
	}
	rawByPID := batchProcessInfo(uniquePIDs)
	resolvedByPID := make(map[int]resolvedProcessMetadata, len(uniquePIDs))
	for _, pid := range uniquePIDs {
		process, project, application, evidence, candidates := buildProcessMetadata(firstListenerByPID[pid], rawByPID[pid])
		resolvedByPID[pid] = resolvedProcessMetadata{
			process:           process,
			project:           project,
			application:       application,
			projectEvidence:   evidence,
			projectCandidates: candidates,
		}
	}

	scanStartedAt := time.Now()
	dockerPorts := dockerPortMetadata()
	launchdJobs := launchdMetadataForPIDs(uniquePIDs)
	services := make([]ServiceRecord, len(listeners))
	activeCacheKeys := make([]string, len(listeners))
	semaphore := make(chan struct{}, 20)
	var wait sync.WaitGroup
	for index, listener := range listeners {
		index, listener := index, listener
		if listener.PID == selfPID {
			services[index] = ServiceRecord{}
			continue
		}
		base := resolvedByPID[listener.PID]
		wait.Add(1)
		go func() {
			defer wait.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			process := base.process
			if process.Name == nil && listener.ProcessName != "" {
				process.Name = pointer(listener.ProcessName)
			}
			if process.Owner == nil && listener.Owner != "" {
				process.Owner = pointer(listener.Owner)
			}
			project := base.project
			application := base.application
			projectEvidence := base.projectEvidence
			projectCandidates := base.projectCandidates
			management := ManagementRecord{Source: "unmanaged"}
			var hostProcessProject *ProjectRecord
			if docker, exists := dockerPorts[listener.Port]; exists {
				management = docker
				hostProcessProject = project
				project = nil
				application = nil
				projectCandidates = []string{}
				projectEvidence = "docker-unattributed"
				projectRoot := docker.Labels["com.docker.compose.project.working_dir"]
				if projectRoot == "" {
					projectRoot = docker.Labels["dev.port-tools.project-root"]
				}
				if projectRoot != "" {
					if dockerProject := findProject(projectRoot); dockerProject != nil {
						project = dockerProject
						projectEvidence = "docker-compose-working-directory"
					}
				}
			} else if launchdJob, exists := launchdJobs[listener.PID]; exists {
				management = launchdJob
			}
			activeCacheKeys[index] = listenerCacheKey(listener, process, management)
			id := stableServiceID(listener)
			logicalID := stableLogicalID(listener, process, project, application, management)
			services[index] = ServiceRecord{
				ID:                 id,
				LogicalID:          logicalID,
				Listener:           ListenerRecord{Address: listener.Address, Port: listener.Port, BindScope: listener.BindScope},
				Process:            process,
				Project:            project,
				Application:        application,
				ProjectEvidence:    projectEvidence,
				ProjectCandidates:  projectCandidates,
				HostProcessProject: hostProcessProject,
				Management:         management,
				Observation:        observeWithPolicy(listener, process, management, target.matches(id, logicalID, process)),
				Relevance:          classifyRelevance(process, project, management),
				Staleness:          StalenessRecord{Reasons: []string{}},
			}
		}()
	}
	wait.Wait()
	active := make(map[string]struct{}, len(activeCacheKeys))
	for _, key := range activeCacheKeys {
		if key != "" {
			active[key] = struct{}{}
		}
	}
	pruneObservationCache(active, scanStartedAt)
	filtered := services[:0]
	for _, service := range services {
		if service.ID != "" {
			filtered = append(filtered, service)
		}
	}
	services = filtered
	sort.Slice(services, func(left, right int) bool { return services[left].Listener.Port < services[right].Listener.Port })
	hostname, _ := os.Hostname()
	return newScanDocument(services, hostname), nil
}
