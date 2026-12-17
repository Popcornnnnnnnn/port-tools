package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var sharedRuntimeHints = []string{
	"com.docker.backend", "docker daemon", "dockerd", "launchd",
	"orbstack helper", "port-tools-core", "port-tools-portless-helper",
}

var (
	dockerContainerTargetPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
)

type StopProcessRecord struct {
	PID              int     `json:"pid"`
	ParentPID        *int    `json:"parentPid,omitempty"`
	Name             *string `json:"name,omitempty"`
	Owner            *string `json:"owner,omitempty"`
	Command          *string `json:"command,omitempty"`
	CWD              *string `json:"cwd,omitempty"`
	Started          *string `json:"started,omitempty"`
	ProjectRoot      string  `json:"projectRoot,omitempty"`
	ApplicationRoot  string  `json:"applicationRoot,omitempty"`
	Reason           string  `json:"reason,omitempty"`
	AmbiguousProject bool    `json:"ambiguousProject,omitempty"`
}

type StopListenerTarget struct {
	PID         int    `json:"pid"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
	CurrentPIDs []int  `json:"currentPids,omitempty"`
}

type GracefulStopPlan struct {
	Signal                  string               `json:"signal"`
	PIDs                    []int                `json:"pids"`
	VerifyListenersReleased []StopListenerTarget `json:"verifyListenersReleased"`
}

type ForceStopPlan struct {
	Signal                         string `json:"signal"`
	AllowedInThisAction            bool   `json:"allowedInThisAction"`
	RequiresSeparateExplicitAction bool   `json:"requiresSeparateExplicitAction"`
}

type StopServiceSummary struct {
	ID               string         `json:"id"`
	Listener         ListenerRecord `json:"listener"`
	ProjectRoot      string         `json:"projectRoot,omitempty"`
	ApplicationRoot  string         `json:"applicationRoot,omitempty"`
	ManagementSource string         `json:"managementSource"`
	ContainerName    string         `json:"containerName,omitempty"`
	LaunchdLabel     string         `json:"launchdLabel,omitempty"`
	LaunchdDomain    string         `json:"launchdDomain,omitempty"`
	LaunchdPlistPath string         `json:"launchdPlistPath,omitempty"`
	LaunchdKeepAlive bool           `json:"launchdKeepAlive,omitempty"`
	LaunchdJobPID    int            `json:"launchdJobPid,omitempty"`
}

type StopPlanRecord struct {
	SchemaVersion    int                 `json:"schemaVersion"`
	Mode             string              `json:"mode"`
	SignalSent       bool                `json:"signalSent"`
	Decision         string              `json:"decision"`
	Scope            string              `json:"scope,omitempty"`
	Reasons          []string            `json:"reasons"`
	Warnings         []string            `json:"warnings,omitempty"`
	SuggestedCommand string              `json:"suggestedCommand,omitempty"`
	Service          StopServiceSummary  `json:"service"`
	RootProcess      StopProcessRecord   `json:"rootProcess"`
	Descendants      []StopProcessRecord `json:"descendants"`
	Exclusions       []StopProcessRecord `json:"exclusions"`
	GracefulPlan     GracefulStopPlan    `json:"gracefulPlan"`
	ForcePlan        ForceStopPlan       `json:"forcePlan"`
	PlanToken        string              `json:"planToken,omitempty"`
	ExpiresAt        string              `json:"expiresAt,omitempty"`
}

type GracefulStopResult struct {
	SchemaVersion                           int                  `json:"schemaVersion"`
	Mode                                    string               `json:"mode"`
	Service                                 StopServiceSummary   `json:"service"`
	Decision                                string               `json:"decision"`
	Reasons                                 []string             `json:"reasons"`
	Signal                                  string               `json:"signal"`
	SignalSent                              bool                 `json:"signalSent"`
	SignaledPIDs                            []int                `json:"signaledPids"`
	TimeoutSeconds                          float64              `json:"timeoutSeconds"`
	ListenersReleased                       bool                 `json:"listenersReleased"`
	RemainingListeners                      []StopListenerTarget `json:"remainingListeners"`
	ForceStopPerformed                      bool                 `json:"forceStopPerformed"`
	ForceStopRequiresSeparateExplicitAction bool                 `json:"forceStopRequiresSeparateExplicitAction"`
	ForceStopAvailable                      bool                 `json:"forceStopAvailable"`
	GracefulAttemptToken                    string               `json:"gracefulAttemptToken,omitempty"`
	Success                                 bool                 `json:"success"`
}

type ForceStopPlanRecord struct {
	SchemaVersion              int                  `json:"schemaVersion"`
	Mode                       string               `json:"mode"`
	Decision                   string               `json:"decision"`
	Reasons                    []string             `json:"reasons"`
	Service                    StopServiceSummary   `json:"service"`
	Processes                  []StopProcessRecord  `json:"processes"`
	VerifyListenersReleased    []StopListenerTarget `json:"verifyListenersReleased"`
	RequiresSecondConfirmation bool                 `json:"requiresSecondConfirmation"`
	PlanToken                  string               `json:"planToken,omitempty"`
	ExpiresAt                  string               `json:"expiresAt,omitempty"`
}

type ForceStopResult struct {
	SchemaVersion      int                  `json:"schemaVersion"`
	Mode               string               `json:"mode"`
	Service            StopServiceSummary   `json:"service"`
	Decision           string               `json:"decision"`
	Reasons            []string             `json:"reasons"`
	Signal             string               `json:"signal"`
	SignalSent         bool                 `json:"signalSent"`
	SignaledPIDs       []int                `json:"signaledPids"`
	ListenersReleased  bool                 `json:"listenersReleased"`
	RemainingListeners []StopListenerTarget `json:"remainingListeners"`
	ForceStopPerformed bool                 `json:"forceStopPerformed"`
	Success            bool                 `json:"success"`
}

type storedStopPlan struct {
	ServiceID   string
	Fingerprint string
	Plan        StopPlanRecord
	ExpiresAt   time.Time
}

type storedGracefulAttempt struct {
	ServiceID   string
	Fingerprint string
	Plan        StopPlanRecord
	ExpiresAt   time.Time
}

type storedForcePlan struct {
	ServiceID   string
	Fingerprint string
	Plan        StopPlanRecord
	ExpiresAt   time.Time
}

type stopManager struct {
	mutex              sync.Mutex
	plans              map[string]storedStopPlan
	gracefulAttempts   map[string]storedGracefulAttempt
	forcePlans         map[string]storedForcePlan
	scan               func() (ScanDocument, error)
	settleDelay        time.Duration
	remainingListeners func([]StopListenerTarget) []StopListenerTarget
	anyPIDAlive        func([]int) bool
	signalPID          func(int, syscall.Signal) error
	bootoutLaunchd     func(string) error
	buildPlan          func(ServiceRecord) (StopPlanRecord, string)
}

func newStopManager() *stopManager {
	return &stopManager{
		plans:            map[string]storedStopPlan{},
		gracefulAttempts: map[string]storedGracefulAttempt{},
		forcePlans:       map[string]storedForcePlan{},
		settleDelay:      500 * time.Millisecond,
	}
}

func (manager *stopManager) findServiceByID(id string) (ServiceRecord, error) {
	var document ScanDocument
	var err error
	if manager.scan != nil {
		document, err = manager.scan()
	} else {
		document, err = scanServices()
	}
	if err != nil {
		return ServiceRecord{}, err
	}
	for _, service := range document.Services {
		if service.ID == id {
			return service, nil
		}
	}
	return ServiceRecord{}, errors.New("service no longer exists")
}

func basicProcessSnapshot() map[int]StopProcessRecord {
	output := runText("/bin/ps", "-axo", "pid=,ppid=,user=,comm=")
	processes := map[int]StopProcessRecord{}
	for _, line := range strings.Split(output, "\n") {
		parts := strings.Fields(strings.TrimSpace(line))
		if len(parts) < 4 {
			continue
		}
		pid, pidError := strconv.Atoi(parts[0])
		parentPID, parentError := strconv.Atoi(parts[1])
		if pidError != nil || parentError != nil {
			continue
		}
		owner := parts[2]
		name := filepath.Base(strings.Join(parts[3:], " "))
		processes[pid] = StopProcessRecord{PID: pid, ParentPID: pointer(parentPID), Owner: pointer(owner), Name: pointer(name)}
	}
	return processes
}

func descendantPIDs(rootPID int, processes map[int]StopProcessRecord) []int {
	children := map[int][]int{}
	for pid, process := range processes {
		if process.ParentPID != nil {
			children[*process.ParentPID] = append(children[*process.ParentPID], pid)
		}
	}
	for parent := range children {
		sort.Ints(children[parent])
	}
	var descendants []int
	pending := append([]int(nil), children[rootPID]...)
	for len(pending) > 0 {
		pid := pending[0]
		pending = pending[1:]
		descendants = append(descendants, pid)
		pending = append(pending, children[pid]...)
	}
	return descendants
}

func enrichStopProcess(process StopProcessRecord) StopProcessRecord {
	listener := discoveredListener{PID: process.PID}
	if process.Name != nil {
		listener.ProcessName = *process.Name
	}
	if process.Owner != nil {
		listener.Owner = *process.Owner
	}
	metadata, project, application, evidence, candidates := processMetadata(listener)
	process.AmbiguousProject = evidence == "ambiguous-command-path" || len(candidates) > 1
	process.ParentPID = metadata.ParentPID
	process.Name = metadata.Name
	process.Owner = metadata.Owner
	process.Command = metadata.Command
	process.CWD = metadata.CWD
	process.Started = metadata.Started
	if project != nil {
		process.ProjectRoot = project.Root
	}
	if application != nil {
		process.ApplicationRoot = application.Root
	}
	return process
}

func stopManagementSource(service ServiceRecord) string {
	if service.Management.Source != "" {
		return service.Management.Source
	}
	identity := strings.ToLower(valueOrEmpty(service.Process.Name) + " " + valueOrEmpty(service.Process.Command))
	if strings.Contains(identity, "docker") {
		return "docker"
	}
	return "unmanaged"
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

const (
	standaloneStopWarning = "target is a standalone process not linked to a Git repository; verify the command before stopping"
	launchdStopWarning    = "target is managed by a user LaunchAgent; stopping will unload it via launchctl bootout so it does not restart automatically"
	restartedStopReason   = "process exited, but a supervisor or parent process restarted a new listener on the same port"
)

type stopPlanEnv struct {
	currentUser        func() string
	currentUID         func() int
	homeDir            func() string
	verifyLaunchdPlist func(plistPath, homeDir string, uid int) bool
	selfPID            int
	processes          func() map[int]StopProcessRecord
	enrich             func(StopProcessRecord) StopProcessRecord
	listeners          func() ([]discoveredListener, error)
	launchd            func(int, map[int]StopProcessRecord) (ManagementRecord, bool)
}

func defaultStopPlanEnv() stopPlanEnv {
	return stopPlanEnv{
		currentUser:        func() string { return runText("/usr/bin/id", "-un") },
		currentUID:         os.Getuid,
		homeDir:            currentUserHomeDir,
		verifyLaunchdPlist: verifyUserLaunchAgentPlist,
		selfPID:            os.Getpid(),
		processes:          basicProcessSnapshot,
		enrich:             enrichStopProcess,
		listeners:          discoverListeners,
		launchd:            launchdMetadataForPIDFresh,
	}
}

func isSystemServiceCommand(command string) bool {
	trimmed := strings.TrimLeft(strings.TrimSpace(command), `"'`)
	lower := strings.ToLower(trimmed)
	for _, prefix := range []string{"/system/", "/usr/libexec/", "/usr/sbin/", "/sbin/", "/library/apple/"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// desktopAppBundleName identifies processes launched directly as macOS GUI
// desktop apps while ignoring Homebrew/framework runtimes and CLI arguments.
func desktopAppBundleName(command string) string {
	cmd := strings.TrimSpace(command)
	if !strings.HasPrefix(cmd, "/") {
		return ""
	}
	lower := strings.ToLower(cmd)
	const marker = ".app/contents/"
	idx := strings.Index(lower, marker)
	if idx < 0 {
		return ""
	}
	prefix := cmd[:idx]
	afterContents := cmd[idx+len(marker):]
	if strings.Contains(prefix, " /") ||
		strings.Contains(prefix, "\t") ||
		strings.Contains(prefix, "'") ||
		strings.Contains(prefix, `"`) ||
		strings.Contains(filepath.Dir(prefix), " -") {
		return ""
	}
	if strings.Contains(strings.ToLower(prefix), ".framework/") {
		return ""
	}
	afterLower := strings.ToLower(afterContents)
	matched := strings.HasPrefix(afterLower, "macos/") ||
		strings.HasPrefix(afterLower, "resources/app.asar.unpacked/") ||
		(strings.HasPrefix(afterLower, "frameworks/") && strings.Contains(afterLower, ".app/contents/macos/"))
	if !matched {
		return ""
	}
	base := filepath.Base(prefix)
	if base == "" || base == "." || base == "/" {
		return ""
	}
	return base
}

func suggestedDockerStopCommand(management ManagementRecord) string {
	if management.Source != "docker" {
		return ""
	}
	containerName := strings.TrimPrefix(strings.TrimSpace(management.ContainerName), "/")
	containerID := strings.TrimSpace(management.ContainerID)
	for _, candidate := range []string{containerName, containerID} {
		if candidate != "" && dockerContainerTargetPattern.MatchString(candidate) {
			return "docker stop " + candidate
		}
	}
	return ""
}

func sharedRuntime(name, cmd *string) string {
	command := strings.ToLower(valueOrEmpty(cmd))
	process := strings.ToLower(valueOrEmpty(name))
	if hint, shared := stringContainsAny(process+" "+command, sharedRuntimeHints); shared {
		return hint
	}
	// Project directories can be named after development tools. Check the
	// executable and subcommand rather than looking through argument paths.
	fields := strings.Fields(command)
	executable := ""
	if len(fields) > 0 {
		executable = filepath.Base(fields[0])
	}
	for _, tool := range []string{"colima", "limactl"} {
		if process == tool || executable == tool {
			return tool
		}
	}
	if (process == "podman" || executable == "podman") && len(fields) > 1 && fields[1] == "machine" {
		return "podman machine"
	}
	return ""
}

func appendUniqueReason(reasons []string, reason string) []string {
	for _, existing := range reasons {
		if existing == reason {
			return reasons
		}
	}
	return append(reasons, reason)
}

func buildStopPlan(service ServiceRecord) (StopPlanRecord, string) {
	return buildStopPlanWithEnv(service, defaultStopPlanEnv())
}

func buildStopPlanWithEnv(service ServiceRecord, env stopPlanEnv) (StopPlanRecord, string) {
	projectRoot := ""
	if service.Project != nil {
		projectRoot = service.Project.Root
	}
	applicationRoot := ""
	if service.Application != nil {
		applicationRoot = service.Application.Root
	}
	currentUser := env.currentUser()
	processes := env.processes()
	management := service.Management
	launchdLookupFailed := false
	if management.Source != "docker" && env.launchd != nil {
		if liveLaunchd, ok := env.launchd(service.Process.PID, processes); ok {
			management = liveLaunchd
		} else if service.Management.Source == "launchd" {
			// Fail closed if a previously launchd-attributed service cannot be
			// freshly verified; never boot out a LaunchAgent from stale cache.
			launchdLookupFailed = true
		}
	}
	serviceWithManagement := service
	serviceWithManagement.Management = management
	managementSource := stopManagementSource(serviceWithManagement)
	containerName := ""
	if managementSource == "docker" {
		containerName = strings.TrimPrefix(strings.TrimSpace(management.ContainerName), "/")
	}
	launchdLabel, launchdDomain, launchdPlistPath := "", "", ""
	launchdKeepAlive := false
	launchdJobPID := 0
	if managementSource == "launchd" {
		launchdLabel = strings.TrimSpace(management.LaunchdLabel)
		launchdDomain = strings.TrimSpace(management.LaunchdDomain)
		launchdPlistPath = strings.TrimSpace(management.LaunchdPlistPath)
		launchdKeepAlive = management.LaunchdKeepAlive
		launchdJobPID = management.LaunchdJobPID
	}
	plan := StopPlanRecord{
		SchemaVersion: 1,
		Mode:          "dry-run",
		Decision:      "eligible",
		Reasons:       []string{},
		Service: StopServiceSummary{
			ID: service.ID, Listener: service.Listener, ProjectRoot: projectRoot,
			ApplicationRoot: applicationRoot, ManagementSource: managementSource,
			ContainerName: containerName, LaunchdLabel: launchdLabel,
			LaunchdDomain: launchdDomain, LaunchdPlistPath: launchdPlistPath,
			LaunchdKeepAlive: launchdKeepAlive, LaunchdJobPID: launchdJobPID,
		},
		Descendants:  []StopProcessRecord{},
		Exclusions:   []StopProcessRecord{},
		GracefulPlan: GracefulStopPlan{Signal: "SIGTERM", PIDs: []int{}, VerifyListenersReleased: []StopListenerTarget{}},
		ForcePlan:    ForceStopPlan{Signal: "SIGKILL", AllowedInThisAction: false, RequiresSeparateExplicitAction: true},
	}

	root, exists := processes[service.Process.PID]
	if exists {
		root = env.enrich(root)
	}
	plan.RootProcess = root
	if launchdLookupFailed {
		plan.Reasons = appendUniqueReason(plan.Reasons, "launchd target identity could not be verified")
	}
	if service.Process.Owner == nil || *service.Process.Owner != currentUser {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target is not owned by the current user")
	}
	if !exists {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target PID no longer exists")
	} else if root.Owner == nil || *root.Owner != currentUser {
		plan.Reasons = appendUniqueReason(plan.Reasons, "current PID owner does not match the scanned owner")
	} else if service.Process.Started != nil && valueOrEmpty(root.Started) != *service.Process.Started {
		plan.Reasons = appendUniqueReason(plan.Reasons, "PID identity changed since the service was scanned")
	} else if service.Process.Command != nil && valueOrEmpty(root.Command) != *service.Process.Command {
		plan.Reasons = appendUniqueReason(plan.Reasons, "process command changed since the service was scanned")
	}
	if managementSource == "docker" {
		plan.Reasons = appendUniqueReason(plan.Reasons, "Docker-published services must be managed through the container, not its daemon")
		plan.SuggestedCommand = suggestedDockerStopCommand(management)
	}

	scannedCmd, freshCmd := valueOrEmpty(service.Process.Command), valueOrEmpty(root.Command)
	isSystemLaunchd := managementSource == "launchd" && strings.HasPrefix(strings.ToLower(launchdPlistPath), "/system/")
	isSystemService := isSystemServiceCommand(scannedCmd) || (exists && isSystemServiceCommand(freshCmd)) || isSystemLaunchd
	if isSystemService {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target is a macOS system service")
	}
	homeDir := ""
	if env.homeDir != nil {
		homeDir = env.homeDir()
	} else {
		homeDir = currentUserHomeDir()
	}
	currentUID := os.Getuid()
	if env.currentUID != nil {
		currentUID = env.currentUID()
	}
	isUserLaunchAgent := managementSource == "launchd" && !launchdLookupFailed && !isSystemService && isCurrentUserLaunchAgent(management, homeDir, currentUID)
	if isUserLaunchAgent && env.verifyLaunchdPlist != nil && !env.verifyLaunchdPlist(launchdPlistPath, homeDir, currentUID) {
		isUserLaunchAgent = false
	}
	isUnmanagedKeepAliveLaunchd := managementSource == "launchd" && !launchdLookupFailed && management.LaunchdKeepAlive && !isSystemService && !isUserLaunchAgent
	if isUnmanagedKeepAliveLaunchd {
		reason := "launchd manages this service and restarts it automatically"
		if launchdLabel != "" {
			reason += ": " + launchdLabel
		}
		plan.Reasons = appendUniqueReason(plan.Reasons, reason)
		plan.SuggestedCommand = suggestedLaunchdStopCommand(management)
	}
	for _, hint := range []string{sharedRuntime(service.Process.Name, service.Process.Command), sharedRuntime(root.Name, root.Command)} {
		if hint != "" {
			plan.Reasons = appendUniqueReason(plan.Reasons, "target appears to be a shared or system runtime: "+hint)
			break
		}
	}
	if managementSource != "docker" && !isSystemService && !isUnmanagedKeepAliveLaunchd && !isUserLaunchAgent {
		appName := ""
		if exists {
			appName = desktopAppBundleName(freshCmd)
		}
		if appName == "" {
			appName = desktopAppBundleName(scannedCmd)
		}
		if appName != "" {
			plan.Reasons = appendUniqueReason(plan.Reasons, "target belongs to desktop application: "+appName)
		}
	}
	if managementSource != "docker" && !isUserLaunchAgent && (service.ProjectEvidence == "ambiguous-command-path" || len(service.ProjectCandidates) > 1 || root.AmbiguousProject) {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target matches multiple Git projects")
	}
	if exists && valueOrEmpty(root.Started) == "" {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target start time could not be verified")
	} else if exists && managementSource != "docker" && !isUserLaunchAgent && (root.ProjectRoot != projectRoot || root.ApplicationRoot != applicationRoot) {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target process tree changed during final revalidation")
	}
	if exists && strings.TrimSpace(freshCmd) == "" && (projectRoot == "" || isUserLaunchAgent) {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target command could not be verified without Git-project ownership")
	}
	if service.Process.PID == env.selfPID {
		plan.Reasons = appendUniqueReason(plan.Reasons, "Port Tools cannot stop its own core process")
	}

	var descendants []int
	included := []StopProcessRecord{}
	if isUserLaunchAgent {
		// Unloading a user LaunchAgent via launchctl bootout terminates the
		// entire job (its root PID plus descendants) and stops KeepAlive from
		// restarting it. Verify every process in the job tree is safe and has
		// verifiable identity.
		treeRootPID := service.Process.PID
		if management.LaunchdJobPID > 1 {
			if _, jobExists := processes[management.LaunchdJobPID]; jobExists {
				treeRootPID = management.LaunchdJobPID
			}
		}
		if treeRootPID == env.selfPID {
			plan.Reasons = appendUniqueReason(plan.Reasons, "Port Tools cannot stop its own core process")
		}
		if jobRoot, ok := processes[treeRootPID]; ok {
			if treeRootPID != service.Process.PID {
				jobRoot = env.enrich(jobRoot)
				jobCmd := valueOrEmpty(jobRoot.Command)
				if jobRoot.Owner == nil || *jobRoot.Owner != currentUser {
					plan.Reasons = appendUniqueReason(plan.Reasons, "target is not owned by the current user")
				} else if valueOrEmpty(jobRoot.Started) == "" || strings.TrimSpace(jobCmd) == "" {
					plan.Reasons = appendUniqueReason(plan.Reasons, "target process identity could not be verified")
				} else if isSystemServiceCommand(jobCmd) {
					plan.Reasons = appendUniqueReason(plan.Reasons, "target is a macOS system service")
				} else if hint := sharedRuntime(jobRoot.Name, jobRoot.Command); hint != "" {
					plan.Reasons = appendUniqueReason(plan.Reasons, "target appears to be a shared or system runtime: "+hint)
				}
			} else {
				jobRoot = root
				jobRoot.ProjectRoot = projectRoot
				jobRoot.ApplicationRoot = applicationRoot
			}
			included = append(included, jobRoot)
		}
		descendants = descendantPIDs(treeRootPID, processes)
		for _, pid := range descendants {
			child := env.enrich(processes[pid])
			childCmd := valueOrEmpty(child.Command)
			if child.Owner == nil || *child.Owner != currentUser {
				plan.Reasons = appendUniqueReason(plan.Reasons, "target is not owned by the current user")
				continue
			}
			if child.PID == env.selfPID {
				plan.Reasons = appendUniqueReason(plan.Reasons, "Port Tools cannot stop its own core process")
				continue
			}
			if valueOrEmpty(child.Started) == "" || strings.TrimSpace(childCmd) == "" {
				plan.Reasons = appendUniqueReason(plan.Reasons, "target process identity could not be verified")
				continue
			}
			if isSystemServiceCommand(childCmd) {
				plan.Reasons = appendUniqueReason(plan.Reasons, "target is a macOS system service")
				continue
			}
			if hint := sharedRuntime(child.Name, child.Command); hint != "" {
				plan.Reasons = appendUniqueReason(plan.Reasons, "target appears to be a shared or system runtime: "+hint)
				continue
			}
			included = append(included, child)
			if child.PID != service.Process.PID {
				plan.Descendants = append(plan.Descendants, child)
			}
		}
		if treeRootPID != service.Process.PID {
			if jobRoot, ok := processes[treeRootPID]; ok {
				plan.Descendants = append(plan.Descendants, env.enrich(jobRoot))
			}
		}
	} else {
		descendants = descendantPIDs(service.Process.PID, processes)
		if exists {
			root.ProjectRoot = projectRoot
			root.ApplicationRoot = applicationRoot
			included = append(included, root)
		}
		for _, pid := range descendants {
			child := env.enrich(processes[pid])
			childCmd := valueOrEmpty(child.Command)
			childShared := sharedRuntime(child.Name, child.Command) != ""
			reason := ""
			if child.Owner == nil || *child.Owner != currentUser {
				reason = "different owner"
			} else if child.PID == env.selfPID {
				reason = "Port Tools core process"
			} else if isSystemServiceCommand(childCmd) || childShared || desktopAppBundleName(childCmd) != "" {
				reason = "shared, system, or desktop application process"
			} else if child.AmbiguousProject || valueOrEmpty(child.Started) == "" || strings.TrimSpace(childCmd) == "" {
				reason = "process identity or project ownership not established"
			} else if child.ProjectRoot != projectRoot {
				reason = "same-project ownership not established"
			} else if applicationRoot != "" && child.ApplicationRoot != applicationRoot {
				reason = "same-application ownership not established"
			}
			if reason != "" {
				child.Reason = reason
				plan.Exclusions = append(plan.Exclusions, child)
			} else {
				included = append(included, child)
				plan.Descendants = append(plan.Descendants, child)
			}
		}
	}

	includedPIDs := map[int]bool{}
	for _, process := range included {
		includedPIDs[process.PID] = true
	}
	if listeners, err := env.listeners(); err == nil {
		for _, listener := range listeners {
			if includedPIDs[listener.PID] {
				plan.GracefulPlan.VerifyListenersReleased = append(plan.GracefulPlan.VerifyListenersReleased, StopListenerTarget{
					PID: listener.PID, Address: listener.Address, Port: listener.Port,
				})
			}
		}
	}
	targetListenerPresent := false
	for _, target := range plan.GracefulPlan.VerifyListenersReleased {
		if target.PID == service.Process.PID && target.Address == service.Listener.Address && target.Port == service.Listener.Port {
			targetListenerPresent = true
			break
		}
	}
	if !targetListenerPresent {
		plan.Reasons = appendUniqueReason(plan.Reasons, "target listener changed before the stop plan was created")
	}
	sort.Slice(plan.GracefulPlan.VerifyListenersReleased, func(left, right int) bool {
		leftTarget := plan.GracefulPlan.VerifyListenersReleased[left]
		rightTarget := plan.GracefulPlan.VerifyListenersReleased[right]
		if leftTarget.Port != rightTarget.Port {
			return leftTarget.Port < rightTarget.Port
		}
		if leftTarget.Address != rightTarget.Address {
			return leftTarget.Address < rightTarget.Address
		}
		return leftTarget.PID < rightTarget.PID
	})
	if isUserLaunchAgent {
		addedPID := map[int]bool{}
		for index := len(descendants) - 1; index >= 0; index-- {
			pid := descendants[index]
			if includedPIDs[pid] && !addedPID[pid] {
				plan.GracefulPlan.PIDs = append(plan.GracefulPlan.PIDs, pid)
				addedPID[pid] = true
			}
		}
		for _, process := range included {
			if !addedPID[process.PID] {
				plan.GracefulPlan.PIDs = append(plan.GracefulPlan.PIDs, process.PID)
				addedPID[process.PID] = true
			}
		}
	} else {
		for index := len(descendants) - 1; index >= 0; index-- {
			if includedPIDs[descendants[index]] {
				plan.GracefulPlan.PIDs = append(plan.GracefulPlan.PIDs, descendants[index])
			}
		}
		if includedPIDs[service.Process.PID] {
			plan.GracefulPlan.PIDs = append(plan.GracefulPlan.PIDs, service.Process.PID)
		}
	}
	if len(plan.Reasons) > 0 {
		plan.Decision = "refused"
		plan.Scope = ""
		plan.Warnings = nil
		plan.GracefulPlan.PIDs = []int{}
	} else if isUserLaunchAgent {
		plan.Scope = "launchd"
		plan.GracefulPlan.Signal = "launchctl bootout"
		plan.Warnings = []string{launchdStopWarning}
	} else if projectRoot != "" {
		plan.Scope = "project"
	} else {
		plan.Scope = "standalone"
		plan.Warnings = []string{standaloneStopWarning}
	}

	fingerprintValue := struct {
		Scope       string
		Service     StopServiceSummary
		Root        StopProcessRecord
		Descendants []StopProcessRecord
		Exclusions  []StopProcessRecord
		PIDs        []int
		Listeners   []StopListenerTarget
	}{plan.Scope, plan.Service, plan.RootProcess, plan.Descendants, plan.Exclusions, plan.GracefulPlan.PIDs, plan.GracefulPlan.VerifyListenersReleased}
	encoded, _ := json.Marshal(fingerprintValue)
	digest := sha256.Sum256(encoded)
	return plan, hex.EncodeToString(digest[:])
}

func (manager *stopManager) buildPlanFor(service ServiceRecord) (StopPlanRecord, string) {
	if manager.buildPlan != nil {
		return manager.buildPlan(service)
	}
	return buildStopPlan(service)
}

func (manager *stopManager) checkRemainingListeners(targets []StopListenerTarget) []StopListenerTarget {
	if manager.remainingListeners != nil {
		return manager.remainingListeners(targets)
	}
	return remainingStopListeners(targets)
}

func defaultAnyPIDAlive(pids []int) bool {
	for _, pid := range pids {
		if pid <= 0 {
			continue
		}
		err := syscall.Kill(pid, 0)
		if err == nil || errors.Is(err, syscall.EPERM) {
			return true
		}
	}
	return false
}

func (manager *stopManager) pidsAlive(pids []int) bool {
	if manager.anyPIDAlive != nil {
		return manager.anyPIDAlive(pids)
	}
	return defaultAnyPIDAlive(pids)
}

func (manager *stopManager) sendSignal(pid int, sig syscall.Signal) error {
	if manager.signalPID != nil {
		return manager.signalPID(pid, sig)
	}
	return syscall.Kill(pid, sig)
}

func (manager *stopManager) runBootout(target string) error {
	if manager.bootoutLaunchd != nil {
		return manager.bootoutLaunchd(target)
	}
	return bootoutLaunchdService(target)
}

// listenersRespawned reports true when every signaled process has already
// exited, yet one or more target ports are already owned by different PIDs.
func (manager *stopManager) listenersRespawned(remaining []StopListenerTarget, plannedPIDs []int) bool {
	if len(remaining) == 0 || len(plannedPIDs) == 0 || manager.pidsAlive(plannedPIDs) {
		return false
	}
	plannedSet := make(map[int]bool, len(plannedPIDs))
	for _, pid := range plannedPIDs {
		plannedSet[pid] = true
	}
	sawReplacement := false
	for _, target := range remaining {
		if len(target.CurrentPIDs) == 0 {
			return false
		}
		for _, currentPID := range target.CurrentPIDs {
			if plannedSet[currentPID] {
				return false
			}
			sawReplacement = true
		}
	}
	return sawReplacement
}

func (manager *stopManager) createPlan(serviceID string) (StopPlanRecord, error) {
	service, err := manager.findServiceByID(serviceID)
	if err != nil {
		return StopPlanRecord{}, err
	}
	plan, fingerprint := manager.buildPlanFor(service)
	if plan.Decision != "eligible" {
		return plan, nil
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return StopPlanRecord{}, err
	}
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(2 * time.Minute)
	plan.PlanToken = token
	plan.ExpiresAt = expiresAt.UTC().Format(time.RFC3339Nano)
	manager.mutex.Lock()
	for key, stored := range manager.plans {
		if time.Now().After(stored.ExpiresAt) {
			delete(manager.plans, key)
		}
	}
	manager.plans[token] = storedStopPlan{ServiceID: serviceID, Fingerprint: fingerprint, Plan: plan, ExpiresAt: expiresAt}
	manager.mutex.Unlock()
	return plan, nil
}

func remainingStopListeners(targets []StopListenerTarget) []StopListenerTarget {
	listeners, err := discoverListeners()
	if err != nil {
		return append([]StopListenerTarget(nil), targets...)
	}
	remaining := []StopListenerTarget{}
	for _, target := range targets {
		currentPIDs := map[int]bool{}
		for _, listener := range listeners {
			if listener.Address == target.Address && listener.Port == target.Port {
				currentPIDs[listener.PID] = true
			}
		}
		if len(currentPIDs) > 0 {
			current := target
			for pid := range currentPIDs {
				current.CurrentPIDs = append(current.CurrentPIDs, pid)
			}
			sort.Ints(current.CurrentPIDs)
			remaining = append(remaining, current)
		}
	}
	return remaining
}

func (manager *stopManager) gracefulStop(serviceID, token string, timeoutSeconds float64) (GracefulStopResult, error) {
	manager.mutex.Lock()
	stored, exists := manager.plans[token]
	delete(manager.plans, token)
	manager.mutex.Unlock()
	if !exists || stored.ServiceID != serviceID {
		return GracefulStopResult{}, errors.New("stop plan token is invalid or already used")
	}
	if time.Now().After(stored.ExpiresAt) {
		return GracefulStopResult{}, errors.New("stop plan token expired; review the service again")
	}
	if timeoutSeconds <= 0 || timeoutSeconds > 30 {
		timeoutSeconds = 5
	}
	result := GracefulStopResult{
		SchemaVersion: 1, Mode: "graceful", Service: stored.Plan.Service, Decision: "eligible",
		Reasons: []string{}, Signal: "SIGTERM", SignaledPIDs: []int{}, TimeoutSeconds: timeoutSeconds,
		RemainingListeners:                      append([]StopListenerTarget(nil), stored.Plan.GracefulPlan.VerifyListenersReleased...),
		ForceStopRequiresSeparateExplicitAction: true,
	}
	service, err := manager.findServiceByID(serviceID)
	if err != nil {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "target disappeared during final revalidation")
		return result, nil
	}
	confirmation, fingerprint := manager.buildPlanFor(service)
	if confirmation.Decision != "eligible" || fingerprint != stored.Fingerprint {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "target process tree changed during final revalidation")
		return result, nil
	}
	launchdNotFound := false
	if confirmation.Scope == "launchd" {
		result.Signal = "launchctl bootout"
		target := strings.TrimSpace(confirmation.Service.LaunchdDomain) + "/" + strings.TrimSpace(confirmation.Service.LaunchdLabel)
		if !launchdDomainPattern.MatchString(strings.TrimSpace(confirmation.Service.LaunchdDomain)) ||
			!launchdLabelPattern.MatchString(strings.TrimSpace(confirmation.Service.LaunchdLabel)) {
			result.Decision = "refused"
			result.Reasons = append(result.Reasons, "launchd target identity could not be verified")
			return result, nil
		}
		if err := manager.runBootout(target); err != nil {
			if errors.Is(err, errLaunchdServiceNotFound) {
				launchdNotFound = true
			} else {
				result.Decision = "partial"
				result.Reasons = append(result.Reasons, fmt.Sprintf("failed to unload LaunchAgent %s: %v", confirmation.Service.LaunchdLabel, err))
			}
		} else {
			result.SignalSent = true
			result.SignaledPIDs = append([]int(nil), confirmation.GracefulPlan.PIDs...)
		}
	} else {
		for _, pid := range confirmation.GracefulPlan.PIDs {
			if err := manager.sendSignal(pid, syscall.SIGTERM); err != nil {
				if errors.Is(err, syscall.ESRCH) {
					continue
				}
				if errors.Is(err, syscall.EPERM) {
					result.Decision = "partial"
					result.Reasons = append(result.Reasons, fmt.Sprintf("permission denied while signalling PID %d", pid))
					break
				}
				result.Decision = "partial"
				result.Reasons = append(result.Reasons, fmt.Sprintf("failed to signal PID %d: %v", pid, err))
				break
			}
			result.SignalSent = true
			result.SignaledPIDs = append(result.SignaledPIDs, pid)
		}
	}
	deadline := time.Now().Add(time.Duration(timeoutSeconds * float64(time.Second)))
	remaining := manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	for len(remaining) > 0 && time.Now().Before(deadline) {
		if manager.listenersRespawned(remaining, confirmation.GracefulPlan.PIDs) {
			break
		}
		time.Sleep(100 * time.Millisecond)
		remaining = manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	}
	if len(remaining) == 0 && (result.SignalSent || launchdNotFound) && manager.settleDelay > 0 {
		time.Sleep(manager.settleDelay)
		remaining = manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	}
	result.RemainingListeners = remaining
	result.ListenersReleased = len(remaining) == 0
	if result.Decision == "eligible" && manager.listenersRespawned(remaining, confirmation.GracefulPlan.PIDs) {
		result.Decision = "restarted"
		result.Reasons = appendUniqueReason(result.Reasons, restartedStopReason)
	}
	if launchdNotFound && result.Decision == "eligible" && !result.ListenersReleased {
		result.Decision = "partial"
		result.Reasons = appendUniqueReason(result.Reasons, "LaunchAgent was already unloaded, but its listener is still running")
	}
	result.Success = result.Decision == "eligible" && result.ListenersReleased
	if result.Decision == "eligible" && result.SignalSent && !result.ListenersReleased {
		if confirmation.Service.ManagementSource != "unmanaged" {
			result.Reasons = appendUniqueReason(result.Reasons, "force stop is limited to unmanaged current-user processes")
		} else if len(confirmation.Exclusions) > 0 {
			result.Reasons = appendUniqueReason(result.Reasons, "force stop is refused because one or more related processes have ambiguous ownership")
		} else {
			attemptTokenBytes := make([]byte, 32)
			if _, err := rand.Read(attemptTokenBytes); err == nil {
				attemptToken := hex.EncodeToString(attemptTokenBytes)
				result.ForceStopAvailable = true
				result.GracefulAttemptToken = attemptToken
				manager.mutex.Lock()
				manager.gracefulAttempts[attemptToken] = storedGracefulAttempt{
					ServiceID:   serviceID,
					Fingerprint: fingerprint,
					Plan:        confirmation,
					ExpiresAt:   time.Now().Add(2 * time.Minute),
				}
				manager.mutex.Unlock()
			}
		}
	}
	return result, nil
}

func randomStopToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

// The confirmation sheet must list the same PIDs in the same order as the signal loop.
func forceReviewProcesses(plan StopPlanRecord) []StopProcessRecord {
	byPID := map[int]StopProcessRecord{plan.RootProcess.PID: plan.RootProcess}
	for _, child := range plan.Descendants {
		byPID[child.PID] = child
	}
	processes := make([]StopProcessRecord, 0, len(plan.GracefulPlan.PIDs))
	for _, pid := range plan.GracefulPlan.PIDs {
		processes = append(processes, byPID[pid])
	}
	return processes
}

func (manager *stopManager) createForcePlan(serviceID, gracefulAttemptToken string) (ForceStopPlanRecord, error) {
	manager.mutex.Lock()
	attempt, exists := manager.gracefulAttempts[gracefulAttemptToken]
	delete(manager.gracefulAttempts, gracefulAttemptToken)
	manager.mutex.Unlock()
	if !exists || attempt.ServiceID != serviceID {
		return ForceStopPlanRecord{}, errors.New("graceful attempt token is invalid or already used")
	}
	if time.Now().After(attempt.ExpiresAt) {
		return ForceStopPlanRecord{}, errors.New("graceful attempt expired; review the service again")
	}
	record := ForceStopPlanRecord{
		SchemaVersion:              1,
		Mode:                       "force-plan",
		Decision:                   "eligible",
		Reasons:                    []string{},
		Service:                    attempt.Plan.Service,
		Processes:                  forceReviewProcesses(attempt.Plan),
		VerifyListenersReleased:    append([]StopListenerTarget(nil), attempt.Plan.GracefulPlan.VerifyListenersReleased...),
		RequiresSecondConfirmation: true,
	}
	if attempt.Plan.Service.ManagementSource != "unmanaged" {
		record.Decision = "refused"
		record.Reasons = append(record.Reasons, "force stop is limited to unmanaged current-user processes")
		return record, nil
	}
	if len(attempt.Plan.Exclusions) > 0 {
		record.Decision = "refused"
		record.Reasons = append(record.Reasons, "force stop is refused because one or more related processes have ambiguous ownership")
		return record, nil
	}
	remaining := manager.checkRemainingListeners(attempt.Plan.GracefulPlan.VerifyListenersReleased)
	if len(remaining) == 0 {
		record.Decision = "refused"
		record.Reasons = append(record.Reasons, "listeners were already released")
		return record, nil
	}
	service, err := manager.findServiceByID(serviceID)
	if err != nil {
		record.Decision = "refused"
		record.Reasons = append(record.Reasons, "target disappeared before force-stop review")
		return record, nil
	}
	confirmation, fingerprint := manager.buildPlanFor(service)
	if confirmation.Decision != "eligible" || fingerprint != attempt.Fingerprint {
		record.Decision = "refused"
		record.Reasons = append(record.Reasons, "target process tree changed after graceful stop")
		return record, nil
	}
	token, err := randomStopToken()
	if err != nil {
		return ForceStopPlanRecord{}, err
	}
	expiresAt := time.Now().Add(30 * time.Second)
	record.PlanToken = token
	record.ExpiresAt = expiresAt.UTC().Format(time.RFC3339Nano)
	manager.mutex.Lock()
	manager.forcePlans[token] = storedForcePlan{ServiceID: serviceID, Fingerprint: fingerprint, Plan: confirmation, ExpiresAt: expiresAt}
	manager.mutex.Unlock()
	return record, nil
}

func (manager *stopManager) forceStop(serviceID, token string) (ForceStopResult, error) {
	manager.mutex.Lock()
	stored, exists := manager.forcePlans[token]
	delete(manager.forcePlans, token)
	manager.mutex.Unlock()
	if !exists || stored.ServiceID != serviceID {
		return ForceStopResult{}, errors.New("force-stop token is invalid or already used")
	}
	if time.Now().After(stored.ExpiresAt) {
		return ForceStopResult{}, errors.New("force-stop token expired; review the service again")
	}
	result := ForceStopResult{
		SchemaVersion:      1,
		Mode:               "force",
		Service:            stored.Plan.Service,
		Decision:           "eligible",
		Reasons:            []string{},
		Signal:             "SIGKILL",
		SignaledPIDs:       []int{},
		RemainingListeners: append([]StopListenerTarget(nil), stored.Plan.GracefulPlan.VerifyListenersReleased...),
	}
	if stored.Plan.Service.ManagementSource != "unmanaged" {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "force stop is limited to unmanaged current-user processes")
		return result, nil
	}
	if len(stored.Plan.Exclusions) > 0 {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "force stop is refused because one or more related processes have ambiguous ownership")
		return result, nil
	}
	service, err := manager.findServiceByID(serviceID)
	if err != nil {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "target disappeared during force-stop revalidation")
		return result, nil
	}
	confirmation, fingerprint := manager.buildPlanFor(service)
	if confirmation.Decision != "eligible" || fingerprint != stored.Fingerprint {
		result.Decision = "refused"
		result.Reasons = append(result.Reasons, "target process tree changed during force-stop revalidation")
		return result, nil
	}
	for _, pid := range confirmation.GracefulPlan.PIDs {
		if err := manager.sendSignal(pid, syscall.SIGKILL); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				continue
			}
			result.Decision = "partial"
			result.Reasons = append(result.Reasons, fmt.Sprintf("failed to force-stop PID %d: %v", pid, err))
			break
		}
		result.SignalSent = true
		result.ForceStopPerformed = true
		result.SignaledPIDs = append(result.SignaledPIDs, pid)
	}
	deadline := time.Now().Add(3 * time.Second)
	remaining := manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	for len(remaining) > 0 && time.Now().Before(deadline) {
		if manager.listenersRespawned(remaining, confirmation.GracefulPlan.PIDs) {
			break
		}
		time.Sleep(100 * time.Millisecond)
		remaining = manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	}
	if len(remaining) == 0 && result.SignalSent && manager.settleDelay > 0 {
		time.Sleep(manager.settleDelay)
		remaining = manager.checkRemainingListeners(confirmation.GracefulPlan.VerifyListenersReleased)
	}
	result.RemainingListeners = remaining
	result.ListenersReleased = len(remaining) == 0
	if result.Decision == "eligible" && manager.listenersRespawned(remaining, confirmation.GracefulPlan.PIDs) {
		result.Decision = "restarted"
		result.Reasons = appendUniqueReason(result.Reasons, restartedStopReason)
	}
	result.Success = result.Decision == "eligible" && result.ForceStopPerformed && result.ListenersReleased
	return result, nil
}
