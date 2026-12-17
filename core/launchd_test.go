package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParseLaunchctlList(t *testing.T) {
	raw := strings.Join([]string{
		"PID\tStatus\tLabel",
		"-\t0\tcom.apple.idle",
		"51390\t-15\tcom.forge.ezbookkeeping",
		"51517\t143\tcom.forge.pi-web",
		"3387\t0\tapplication.com.t3tools.t3code.1.2",
		"bad\t0\tignored",
	}, "\n")
	got := parseLaunchctlList(raw)
	if len(got) != 3 {
		t.Fatalf("len(jobs) = %d, want 3 (%v)", len(got), got)
	}
	if got[51390] != "com.forge.ezbookkeeping" || got[51517] != "com.forge.pi-web" {
		t.Fatalf("unexpected jobs map: %v", got)
	}
}

func TestParseLaunchctlPrint(t *testing.T) {
	t.Run("keepalive property ignores nested coalition type", func(t *testing.T) {
		sample := `gui/501/com.forge.ezbookkeeping = {
	active count = 1
	path = /Users/forge/Library/LaunchAgents/com.forge.ezbookkeeping.plist
	type = LaunchAgent
	state = running
	domain = gui/501 [100020]
	resource coalition = {
		type = resource
		state = active
	}
	properties = keepalive | runatload | inferred program | system service
}`
		meta, ok := parseLaunchctlPrint("com.forge.ezbookkeeping", "gui/501", sample)
		if !ok {
			t.Fatal("expected parseLaunchctlPrint to succeed")
		}
		if meta.Type != "LaunchAgent" || meta.Domain != "gui/501" || !meta.KeepAlive {
			t.Fatalf("unexpected meta: %#v", meta)
		}
		if meta.PlistPath != "/Users/forge/Library/LaunchAgents/com.forge.ezbookkeeping.plist" {
			t.Fatalf("unexpected plist path: %q", meta.PlistPath)
		}
	})

	t.Run("conditional keepalive semaphores mark KeepAlive", func(t *testing.T) {
		for _, semaphore := range []string{
			"successful exit => 0",
			"crashed => 1",
			"path state => 1",
			"network state => 1",
			"other job enabled => 1",
		} {
			sample := fmt.Sprintf(`gui/501/com.forge.conditional = {
	path = /Users/forge/Library/LaunchAgents/com.forge.conditional.plist
	type = LaunchAgent
	domain = gui/501 [100020]
	semaphores = {
		%s
	}
	properties = runatload | inferred program | system service
}`, semaphore)
			meta, ok := parseLaunchctlPrint("com.forge.conditional", "gui/501", sample)
			if !ok || !meta.KeepAlive || meta.Type != "LaunchAgent" {
				t.Fatalf("semaphore %q: expected KeepAlive LaunchAgent, got ok=%t meta=%#v", semaphore, ok, meta)
			}
		}
	})

	t.Run("launch only once submitted helper is not keepalive", func(t *testing.T) {
		sample := `gui/501/com.example.sparkle-progress = {
	path = (submitted by Installer[91209])
	type = Submitted
	domain = gui/501 [100020]
	semaphores = {
		successful exit => 0
	}
	properties = launch only once | inferred program
}`
		meta, ok := parseLaunchctlPrint("com.example.sparkle-progress", "gui/501", sample)
		if !ok || meta.KeepAlive || !meta.LaunchOnlyOnce {
			t.Fatalf("unexpected meta: ok=%t meta=%#v", ok, meta)
		}
		if _, matched := launchdJobFromMetadata(meta, 0); matched {
			t.Fatal("launch-only-once Submitted job should not match launchd management")
		}
	})

	t.Run("abandon process group without keepalive", func(t *testing.T) {
		sample := `gui/501/com.superlogical.rex.server = {
	path = /Users/forge/Library/Application Support/rex/server.plist
	type = LaunchAgent
	domain = gui/501 [100020]
	properties = abandon process group | inferred program
}`
		meta, ok := parseLaunchctlPrint("com.superlogical.rex.server", "gui/501", sample)
		if !ok || meta.KeepAlive || !meta.AbandonProcessGroup {
			t.Fatalf("unexpected meta: ok=%t meta=%#v", ok, meta)
		}
		if _, matched := launchdJobFromMetadata(meta, 1); matched {
			t.Fatal("descendant of abandon-process-group non-KeepAlive agent must not be attributed")
		}
	})
}

func TestResolveLaunchdForPID(t *testing.T) {
	jobs := map[int]string{
		51390: "com.forge.ezbookkeeping",
		51517: "com.forge.pi-web",
		3387:  "application.com.t3tools.t3code.1.2",
		9000:  "com.superlogical.rex.server",
		9100:  "actions.runner.org-repo.runner-1",
		9200:  "com.forge.abandoned-keepalive",
	}
	ppids := map[int]int{
		51390: 1,
		51517: 1,
		51523: 51517, // next-server child of pi-web.js
		3387:  1,
		42675: 3387, // dev server launched inside T3 Code
		9000:  1,
		9001:  9000, // dev server launched inside rex
		9100:  1,
		9101:  9100, // test server launched inside non-KeepAlive CI runner
		9200:  1,
		9201:  9200, // detached child of AbandonProcessGroup KeepAlive agent
		7001:  7002, // cycle guard
		7002:  7001,
	}
	inspect := func(label string, _ int) (launchdJobMetadata, bool) {
		switch label {
		case "com.forge.ezbookkeeping", "com.forge.pi-web":
			return launchdJobMetadata{
				Label:     label,
				Domain:    "gui/501",
				PlistPath: "/Users/forge/Library/LaunchAgents/" + label + ".plist",
				Type:      "LaunchAgent",
				KeepAlive: true,
			}, true
		case "com.superlogical.rex.server":
			return launchdJobMetadata{
				Label:               label,
				Domain:              "gui/501",
				PlistPath:           "/Users/forge/Library/Application Support/rex/server.plist",
				Type:                "LaunchAgent",
				AbandonProcessGroup: true,
			}, true
		case "actions.runner.org-repo.runner-1":
			return launchdJobMetadata{
				Label:     label,
				Domain:    "gui/501",
				PlistPath: "/Users/runner/Library/LaunchAgents/" + label + ".plist",
				Type:      "LaunchAgent",
				KeepAlive: false,
			}, true
		case "com.forge.abandoned-keepalive":
			return launchdJobMetadata{
				Label:               label,
				Domain:              "gui/501",
				PlistPath:           "/Users/forge/Library/LaunchAgents/" + label + ".plist",
				Type:                "LaunchAgent",
				KeepAlive:           true,
				AbandonProcessGroup: true,
			}, true
		default:
			return launchdJobMetadata{}, false
		}
	}

	if rec, ok := resolveLaunchdForPID(51390, jobs, ppids, inspect); !ok || rec.Source != "launchd" || rec.LaunchdLabel != "com.forge.ezbookkeeping" || !rec.LaunchdKeepAlive {
		t.Fatalf("direct launchd job = ok:%t %#v", ok, rec)
	}
	if rec, ok := resolveLaunchdForPID(51523, jobs, ppids, inspect); !ok || rec.Source != "launchd" || rec.LaunchdLabel != "com.forge.pi-web" || !rec.LaunchdKeepAlive {
		t.Fatalf("child of launchd job = ok:%t %#v", ok, rec)
	}
	if rec, ok := resolveLaunchdForPID(42675, jobs, ppids, inspect); ok {
		t.Fatalf("child of GUI app should not match launchd: %#v", rec)
	}
	if rec, ok := resolveLaunchdForPID(9001, jobs, ppids, inspect); ok {
		t.Fatalf("child of abandon-process-group agent should not match launchd: %#v", rec)
	}
	if rec, ok := resolveLaunchdForPID(9101, jobs, ppids, inspect); ok {
		t.Fatalf("child of non-KeepAlive CI runner LaunchAgent should not match launchd: %#v", rec)
	}
	if rec, ok := resolveLaunchdForPID(9100, jobs, ppids, inspect); !ok || rec.LaunchdLabel != "actions.runner.org-repo.runner-1" || rec.LaunchdKeepAlive {
		t.Fatalf("direct non-KeepAlive LaunchAgent should still match at depth 0: ok=%t %#v", ok, rec)
	}
	if rec, ok := resolveLaunchdForPID(9201, jobs, ppids, inspect); ok {
		t.Fatalf("child of AbandonProcessGroup KeepAlive agent should not match launchd: %#v", rec)
	}
	if rec, ok := resolveLaunchdForPID(7001, jobs, ppids, inspect); ok {
		t.Fatalf("cyclic ppids should not match launchd: %#v", rec)
	}
}

func TestSuggestedLaunchdStopCommand(t *testing.T) {
	cases := []struct {
		mgmt ManagementRecord
		want string
	}{
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "com.forge.ezbookkeeping", LaunchdDomain: "gui/501", LaunchdPlistPath: "/Users/forge/Library/LaunchAgents/com.forge.ezbookkeeping.plist", LaunchdKeepAlive: true},
			"launchctl bootout gui/501/com.forge.ezbookkeeping",
		},
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "homebrew.mxcl.redis", LaunchdDomain: "gui/501", LaunchdPlistPath: "/Users/forge/Library/LaunchAgents/homebrew.mxcl.redis.plist", LaunchdKeepAlive: true},
			"brew services stop redis",
		},
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "homebrew.mxcl.postgresql@16", LaunchdDomain: "gui/501", LaunchdKeepAlive: true},
			"brew services stop postgresql@16",
		},
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "com.apple.controlcenter", LaunchdDomain: "gui/501", LaunchdPlistPath: "/System/Library/LaunchAgents/com.apple.controlcenter.plist", LaunchdKeepAlive: true},
			"",
		},
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "com.evil;rm -rf /", LaunchdDomain: "gui/501", LaunchdKeepAlive: true},
			"",
		},
		{
			ManagementRecord{Source: "launchd", LaunchdLabel: "com.forge.valid", LaunchdDomain: "system", LaunchdKeepAlive: true},
			"",
		},
		{
			ManagementRecord{Source: "unmanaged", LaunchdLabel: "com.forge.ezbookkeeping", LaunchdDomain: "gui/501"},
			"",
		},
	}
	for _, tc := range cases {
		if got := suggestedLaunchdStopCommand(tc.mgmt); got != tc.want {
			t.Fatalf("suggestedLaunchdStopCommand(%#v) = %q, want %q", tc.mgmt, got, tc.want)
		}
	}
}

func TestBuildStopPlanLaunchd(t *testing.T) {
	started := "Thu Dec 17 15:10:29 2026"
	owner := "forge"
	makeProc := func(pid int, name, cmd string) StopProcessRecord {
		return StopProcessRecord{
			PID:     pid,
			Owner:   pointer(owner),
			Name:    pointer(name),
			Command: pointer(cmd),
			Started: pointer(started),
		}
	}

	t.Run("KeepAlive LaunchAgent is refused with bootout command", func(t *testing.T) {
		proc := makeProc(501, "ezbookkeeping", "/Users/forge/Library/Application Support/ezBookkeeping/ezbookkeeping server run")
		env := stopPlanEnv{
			currentUser: func() string { return owner },
			selfPID:     999,
			processes:   func() map[int]StopProcessRecord { return map[int]StopProcessRecord{501: proc} },
			enrich:      func(p StopProcessRecord) StopProcessRecord { return p },
			listeners: func() ([]discoveredListener, error) {
				return []discoveredListener{{PID: 501, Address: "127.0.0.1", Port: 8080}}, nil
			},
			launchd: func(pid int, _ map[int]StopProcessRecord) (ManagementRecord, bool) {
				if pid == 501 {
					return ManagementRecord{
						Source:           "launchd",
						LaunchdLabel:     "com.forge.ezbookkeeping",
						LaunchdDomain:    "gui/501",
						LaunchdPlistPath: "/Users/forge/Library/LaunchAgents/com.forge.ezbookkeeping.plist",
						LaunchdKeepAlive: true,
					}, true
				}
				return ManagementRecord{}, false
			},
		}
		service := ServiceRecord{
			ID:         "ezb",
			Listener:   ListenerRecord{Address: "127.0.0.1", Port: 8080},
			Process:    ProcessRecord{PID: 501, Owner: proc.Owner, Name: proc.Name, Command: proc.Command, Started: proc.Started},
			Management: ManagementRecord{Source: "unmanaged"},
		}
		plan, _ := buildStopPlanWithEnv(service, env)
		if plan.Decision != "refused" || plan.PlanToken != "" || len(plan.GracefulPlan.PIDs) != 0 {
			t.Fatalf("expected refused plan, got decision=%s pids=%v reasons=%v", plan.Decision, plan.GracefulPlan.PIDs, plan.Reasons)
		}
		if plan.SuggestedCommand != "launchctl bootout gui/501/com.forge.ezbookkeeping" {
			t.Fatalf("suggestedCommand = %q", plan.SuggestedCommand)
		}
		if plan.Service.ManagementSource != "launchd" || plan.Service.LaunchdLabel != "com.forge.ezbookkeeping" {
			t.Fatalf("unexpected plan service summary: %#v", plan.Service)
		}
		wantReason := "launchd manages this service and restarts it automatically: com.forge.ezbookkeeping"
		if len(plan.Reasons) != 1 || plan.Reasons[0] != wantReason {
			t.Fatalf("reasons = %v, want [%q]", plan.Reasons, wantReason)
		}
	})

	t.Run("KeepAlive LaunchAgent wrapping desktop app reports launchd reason", func(t *testing.T) {
		proc := makeProc(502, "T3 HTML Links", "/Users/forge/Applications/T3 HTML Links.app/Contents/MacOS/T3 HTML Links")
		env := stopPlanEnv{
			currentUser: func() string { return owner },
			selfPID:     999,
			processes:   func() map[int]StopProcessRecord { return map[int]StopProcessRecord{502: proc} },
			enrich:      func(p StopProcessRecord) StopProcessRecord { return p },
			listeners: func() ([]discoveredListener, error) {
				return []discoveredListener{{PID: 502, Address: "127.0.0.1", Port: 8123}}, nil
			},
		}
		service := ServiceRecord{
			ID:       "t3-links",
			Listener: ListenerRecord{Address: "127.0.0.1", Port: 8123},
			Process:  ProcessRecord{PID: 502, Owner: proc.Owner, Name: proc.Name, Command: proc.Command, Started: proc.Started},
			Management: ManagementRecord{
				Source:           "launchd",
				LaunchdLabel:     "com.forge.t3-html-links",
				LaunchdDomain:    "gui/501",
				LaunchdPlistPath: "/Users/forge/Library/LaunchAgents/com.forge.t3-html-links.plist",
				LaunchdKeepAlive: true,
			},
		}
		plan, _ := buildStopPlanWithEnv(service, env)
		if plan.Decision != "refused" || plan.SuggestedCommand != "launchctl bootout gui/501/com.forge.t3-html-links" {
			t.Fatalf("unexpected plan: decision=%s suggest=%q reasons=%v", plan.Decision, plan.SuggestedCommand, plan.Reasons)
		}
		for _, r := range plan.Reasons {
			if strings.Contains(r, "desktop application") {
				t.Fatalf("unexpected contradictory desktop app reason alongside KeepAlive launchd: %v", plan.Reasons)
			}
		}
	})

	t.Run("System LaunchAgent stays protected without bootout command", func(t *testing.T) {
		proc := makeProc(503, "ControlCenter", "/System/Library/CoreServices/ControlCenter.app/Contents/MacOS/ControlCenter")
		env := stopPlanEnv{
			currentUser: func() string { return owner },
			selfPID:     999,
			processes:   func() map[int]StopProcessRecord { return map[int]StopProcessRecord{503: proc} },
			enrich:      func(p StopProcessRecord) StopProcessRecord { return p },
			listeners: func() ([]discoveredListener, error) {
				return []discoveredListener{{PID: 503, Address: "127.0.0.1", Port: 5000}}, nil
			},
		}
		service := ServiceRecord{
			ID:       "cc",
			Listener: ListenerRecord{Address: "127.0.0.1", Port: 5000},
			Process:  ProcessRecord{PID: 503, Owner: proc.Owner, Name: proc.Name, Command: proc.Command, Started: proc.Started},
			Management: ManagementRecord{
				Source:           "launchd",
				LaunchdLabel:     "com.apple.controlcenter",
				LaunchdDomain:    "gui/501",
				LaunchdPlistPath: "/System/Library/LaunchAgents/com.apple.controlcenter.plist",
				LaunchdKeepAlive: true,
			},
		}
		plan, _ := buildStopPlanWithEnv(service, env)
		if plan.Decision != "refused" || plan.SuggestedCommand != "" {
			t.Fatalf("system LaunchAgent should be refused without bootout command: decision=%s suggest=%q reasons=%v", plan.Decision, plan.SuggestedCommand, plan.Reasons)
		}
		if len(plan.Reasons) != 1 || plan.Reasons[0] != "target is a macOS system service" {
			t.Fatalf("unexpected system LaunchAgent reasons: %v", plan.Reasons)
		}
	})

	t.Run("non-KeepAlive user LaunchAgent stays eligible for graceful stop", func(t *testing.T) {
		proc := makeProc(504, "worker", "/opt/homebrew/bin/python3 /Users/forge/worker.py")
		env := stopPlanEnv{
			currentUser: func() string { return owner },
			selfPID:     999,
			processes:   func() map[int]StopProcessRecord { return map[int]StopProcessRecord{504: proc} },
			enrich:      func(p StopProcessRecord) StopProcessRecord { return p },
			listeners: func() ([]discoveredListener, error) {
				return []discoveredListener{{PID: 504, Address: "127.0.0.1", Port: 8766}}, nil
			},
		}
		service := ServiceRecord{
			ID:       "worker",
			Listener: ListenerRecord{Address: "127.0.0.1", Port: 8766},
			Process:  ProcessRecord{PID: 504, Owner: proc.Owner, Name: proc.Name, Command: proc.Command, Started: proc.Started},
			Management: ManagementRecord{
				Source:           "launchd",
				LaunchdLabel:     "com.popcornnn.photo-search.worker",
				LaunchdDomain:    "gui/501",
				LaunchdPlistPath: "/Users/forge/Library/LaunchAgents/com.popcornnn.photo-search.worker.plist",
				LaunchdKeepAlive: false,
			},
		}
		plan, _ := buildStopPlanWithEnv(service, env)
		if plan.Decision != "eligible" || plan.Scope != "standalone" {
			t.Fatalf("non-KeepAlive LaunchAgent should be eligible: decision=%s scope=%s reasons=%v", plan.Decision, plan.Scope, plan.Reasons)
		}
	})
}

func TestStableLogicalIDPreservesIdentityAcrossLaunchdAttribution(t *testing.T) {
	listener := discoveredListener{PID: 51523, Address: "127.0.0.1", Port: 30141}
	process := ProcessRecord{PID: 51523, Name: pointer("node"), Command: pointer("next-server (v16.3.8)")}
	project := &ProjectRecord{Root: "/opt/homebrew", Name: "homebrew"}
	app := &ApplicationRecord{Root: "/opt/homebrew/lib/node_modules/@agegr/pi-web", Name: "@agegr/pi-web"}

	unmanagedID := stableLogicalID(listener, process, project, app, ManagementRecord{Source: "unmanaged"})
	launchdID := stableLogicalID(listener, process, project, app, ManagementRecord{
		Source:           "launchd",
		LaunchdLabel:     "com.forge.pi-web",
		LaunchdDomain:    "gui/501",
		LaunchdKeepAlive: true,
	})
	if unmanagedID != launchdID {
		t.Fatalf("logical ID changed after launchd attribution: %q != %q", unmanagedID, launchdID)
	}
}

func TestStopDetectsSupervisorRespawn(t *testing.T) {
	makePlan := func(service ServiceRecord) (StopPlanRecord, string) {
		return StopPlanRecord{
			SchemaVersion: 1,
			Mode:          "dry-run",
			Decision:      "eligible",
			Scope:         "standalone",
			Service: StopServiceSummary{
				ID:               service.ID,
				Listener:         service.Listener,
				ManagementSource: "unmanaged",
			},
			RootProcess: StopProcessRecord{PID: service.Process.PID},
			GracefulPlan: GracefulStopPlan{
				Signal: "SIGTERM",
				PIDs:   []int{service.Process.PID},
				VerifyListenersReleased: []StopListenerTarget{
					{PID: service.Process.PID, Address: service.Listener.Address, Port: service.Listener.Port},
				},
			},
		}, "fixed-fingerprint"
	}

	service := ServiceRecord{
		ID:         "svc-respawn",
		Listener:   ListenerRecord{Address: "127.0.0.1", Port: 19991},
		Process:    ProcessRecord{PID: 1001},
		Management: ManagementRecord{Source: "unmanaged"},
	}

	t.Run("graceful stop detects immediate replacement PID without offering force stop", func(t *testing.T) {
		manager := newStopManager()
		manager.settleDelay = 10 * time.Millisecond
		manager.scan = func() (ScanDocument, error) { return ScanDocument{Services: []ServiceRecord{service}}, nil }
		manager.buildPlan = makePlan
		manager.signalPID = func(int, syscall.Signal) error { return nil }
		manager.anyPIDAlive = func([]int) bool { return false }
		manager.remainingListeners = func(targets []StopListenerTarget) []StopListenerTarget {
			target := targets[0]
			target.CurrentPIDs = []int{2002}
			return []StopListenerTarget{target}
		}

		plan, err := manager.createPlan(service.ID)
		if err != nil || plan.PlanToken == "" {
			t.Fatalf("createPlan failed: err=%v plan=%#v", err, plan)
		}
		started := time.Now()
		res, err := manager.gracefulStop(service.ID, plan.PlanToken, 5)
		if err != nil {
			t.Fatalf("gracefulStop error: %v", err)
		}
		if time.Since(started) > 2*time.Second {
			t.Fatalf("gracefulStop waited too long on already-respawned listener: %v", time.Since(started))
		}
		if res.Decision != "restarted" || res.Success || res.ForceStopAvailable || res.GracefulAttemptToken != "" {
			t.Fatalf("unexpected respawn result: %#v", res)
		}
		if len(res.Reasons) == 0 || res.Reasons[0] != restartedStopReason {
			t.Fatalf("unexpected reasons: %v", res.Reasons)
		}
	})

	t.Run("graceful stop settle check catches respawn after brief release", func(t *testing.T) {
		manager := newStopManager()
		manager.settleDelay = 15 * time.Millisecond
		manager.scan = func() (ScanDocument, error) { return ScanDocument{Services: []ServiceRecord{service}}, nil }
		manager.buildPlan = makePlan
		manager.signalPID = func(int, syscall.Signal) error { return nil }
		manager.anyPIDAlive = func([]int) bool { return false }
		calls := 0
		manager.remainingListeners = func(targets []StopListenerTarget) []StopListenerTarget {
			calls++
			if calls == 1 {
				return nil
			}
			target := targets[0]
			target.CurrentPIDs = []int{2003}
			return []StopListenerTarget{target}
		}

		plan, err := manager.createPlan(service.ID)
		if err != nil {
			t.Fatalf("createPlan error: %v", err)
		}
		res, err := manager.gracefulStop(service.ID, plan.PlanToken, 2)
		if err != nil {
			t.Fatalf("gracefulStop error: %v", err)
		}
		if res.Decision != "restarted" || res.Success || res.ListenersReleased || res.ForceStopAvailable {
			t.Fatalf("expected settle check to catch respawn, got %#v", res)
		}
	})

	t.Run("inspectLaunchdJobWithRunner falls back to user domain", func(t *testing.T) {
		var tried []string
		meta, ok := inspectLaunchdJobWithRunner("com.forge.headless", []string{"gui/501", "user/501"}, func(target string) string {
			tried = append(tried, target)
			if target == "user/501/com.forge.headless" {
				return `user/501/com.forge.headless = {
	path = /Users/forge/Library/LaunchAgents/com.forge.headless.plist
	type = LaunchAgent
	domain = user/501 [100020]
	properties = keepalive | runatload
}`
			}
			return ""
		})
		if !ok || meta.Domain != "user/501" || !meta.KeepAlive {
			t.Fatalf("fallback failed: ok=%t meta=%#v tried=%v", ok, meta, tried)
		}
		if len(tried) != 2 || tried[0] != "gui/501/com.forge.headless" || tried[1] != "user/501/com.forge.headless" {
			t.Fatalf("unexpected probe order: %v", tried)
		}
	})

	t.Run("non-KeepAlive LaunchAgent timeout does not offer Force Stop", func(t *testing.T) {
		manager := newStopManager()
		manager.settleDelay = 10 * time.Millisecond
		launchdSvc := ServiceRecord{
			ID:         "svc-launchd-noka",
			Listener:   ListenerRecord{Address: "127.0.0.1", Port: 19992},
			Process:    ProcessRecord{PID: 1002},
			Management: ManagementRecord{Source: "launchd", LaunchdLabel: "com.forge.worker", LaunchdKeepAlive: false},
		}
		manager.scan = func() (ScanDocument, error) { return ScanDocument{Services: []ServiceRecord{launchdSvc}}, nil }
		manager.buildPlan = func(s ServiceRecord) (StopPlanRecord, string) {
			return StopPlanRecord{
				SchemaVersion: 1,
				Mode:          "dry-run",
				Decision:      "eligible",
				Scope:         "standalone",
				Service: StopServiceSummary{
					ID:               s.ID,
					Listener:         s.Listener,
					ManagementSource: "launchd",
					LaunchdLabel:     "com.forge.worker",
				},
				RootProcess: StopProcessRecord{PID: s.Process.PID},
				GracefulPlan: GracefulStopPlan{
					Signal: "SIGTERM",
					PIDs:   []int{s.Process.PID},
					VerifyListenersReleased: []StopListenerTarget{
						{PID: s.Process.PID, Address: s.Listener.Address, Port: s.Listener.Port},
					},
				},
			}, "launchd-fp"
		}
		manager.signalPID = func(int, syscall.Signal) error { return nil }
		manager.anyPIDAlive = func([]int) bool { return true }
		manager.remainingListeners = func(targets []StopListenerTarget) []StopListenerTarget {
			target := targets[0]
			target.CurrentPIDs = []int{1002}
			return []StopListenerTarget{target}
		}

		plan, err := manager.createPlan(launchdSvc.ID)
		if err != nil || plan.PlanToken == "" {
			t.Fatalf("createPlan error: %v", err)
		}
		res, err := manager.gracefulStop(launchdSvc.ID, plan.PlanToken, 0.05)
		if err != nil {
			t.Fatalf("gracefulStop error: %v", err)
		}
		if res.Success || res.ForceStopAvailable || res.GracefulAttemptToken != "" {
			t.Fatalf("launchd timeout must not offer force stop: %#v", res)
		}
		if len(res.Reasons) == 0 || res.Reasons[0] != "force stop is limited to unmanaged current-user processes" {
			t.Fatalf("unexpected reasons: %v", res.Reasons)
		}
	})

	t.Run("force stop also detects supervisor respawn", func(t *testing.T) {
		manager := newStopManager()
		manager.settleDelay = 10 * time.Millisecond
		manager.scan = func() (ScanDocument, error) { return ScanDocument{Services: []ServiceRecord{service}}, nil }
		manager.buildPlan = makePlan
		manager.signalPID = func(int, syscall.Signal) error { return nil }
		manager.anyPIDAlive = func([]int) bool { return false }
		manager.remainingListeners = func(targets []StopListenerTarget) []StopListenerTarget {
			target := targets[0]
			target.CurrentPIDs = []int{2004}
			return []StopListenerTarget{target}
		}
		plan, fp := makePlan(service)
		manager.forcePlans["force-tok"] = storedForcePlan{
			ServiceID:   service.ID,
			Fingerprint: fp,
			Plan:        plan,
			ExpiresAt:   time.Now().Add(time.Minute),
		}
		res, err := manager.forceStop(service.ID, "force-tok")
		if err != nil {
			t.Fatalf("forceStop error: %v", err)
		}
		if res.Decision != "restarted" || res.Success || len(res.Reasons) == 0 || res.Reasons[0] != restartedStopReason {
			t.Fatalf("expected restarted forceStop result, got %#v", res)
		}
	})
}

func TestGracefulStopDetectsLiveSubprocessRespawn(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available")
	}
	reservation, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	port := reservation.Addr().(*net.TCPAddr).Port
	_ = reservation.Close()

	// Supervisor keeps a child HTTP server running on the same port and respawns
	// it immediately whenever the child exits on SIGTERM.
	childCode := fmt.Sprintf(
		"import http.server,signal,sys\n"+
			"class S(http.server.HTTPServer):\n"+
			"  allow_reuse_address=True\n"+
			"signal.signal(signal.SIGTERM,lambda *_:sys.exit(0))\n"+
			"S(('127.0.0.1',%d),http.server.BaseHTTPRequestHandler).serve_forever()\n",
		port,
	)
	supervisorCode := fmt.Sprintf(
		"import signal,subprocess,sys,time\n"+
			"child=None\n"+
			"running=True\n"+
			"def stop(*_):\n"+
			"  global running\n"+
			"  running=False\n"+
			"  if child and child.poll() is None:\n"+
			"    child.kill()\n"+
			"  sys.exit(0)\n"+
			"signal.signal(signal.SIGTERM,stop)\n"+
			"while running:\n"+
			"  child=subprocess.Popen([sys.executable,'-c',%q])\n"+
			"  child.wait()\n"+
			"  if not running:\n"+
			"    break\n"+
			"  time.sleep(0.05)\n",
		childCode,
	)

	supervisor := exec.Command("python3", "-c", supervisorCode)
	supervisor.Dir = os.TempDir()
	if err := supervisor.Start(); err != nil {
		t.Fatalf("start supervisor: %v", err)
	}
	t.Cleanup(func() {
		if supervisor.Process != nil {
			_ = supervisor.Process.Signal(syscall.SIGTERM)
			done := make(chan struct{})
			go func() {
				_ = supervisor.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				_ = supervisor.Process.Kill()
				_ = supervisor.Wait()
			}
		}
	})

	// Wait until the child listener appears in scanServices.
	var target ServiceRecord
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		doc, scanErr := scanServices()
		if scanErr == nil {
			for _, svc := range doc.Services {
				if svc.Listener.Port == port {
					target = svc
					break
				}
			}
		}
		if target.ID != "" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if target.ID == "" {
		t.Fatalf("supervised child listener on port %d was never discovered", port)
	}

	manager := newStopManager()
	manager.settleDelay = 500 * time.Millisecond
	plan, err := manager.createPlan(target.ID)
	if err != nil || plan.Decision != "eligible" || plan.PlanToken == "" {
		t.Fatalf("expected eligible plan for unmanaged child listener, got err=%v plan=%#v", err, plan)
	}
	result, err := manager.gracefulStop(target.ID, plan.PlanToken, 2)
	if err != nil {
		t.Fatalf("gracefulStop error: %v", err)
	}
	if result.Decision != "restarted" || result.Success || result.ForceStopAvailable {
		t.Fatalf("expected live respawn detection, got decision=%s success=%t force=%t remaining=%#v reasons=%v",
			result.Decision, result.Success, result.ForceStopAvailable, result.RemainingListeners, result.Reasons)
	}
}
