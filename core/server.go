package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var unsolicitedHTTPNoise = []byte("Unsolicited response received on idle HTTP channel")

type filteredLogWriter struct {
	target io.Writer
}

func (writer *filteredLogWriter) Write(payload []byte) (int, error) {
	if bytes.Contains(payload, unsolicitedHTTPNoise) {
		return len(payload), nil
	}
	return writer.target.Write(payload)
}

var version = "development"

type coreServer struct {
	routes        *routeManager
	state         *inventoryStateManager
	stops         *stopManager
	instanceToken string
	scanMutex     sync.Mutex
	cachedScan    ScanDocument
	cachedScanAt  time.Time
}

type serviceEventIdentity struct {
	ID          string                   `json:"id"`
	LogicalID   string                   `json:"logicalId"`
	Listener    ListenerRecord           `json:"listener"`
	Process     ProcessRecord            `json:"process"`
	Project     *ProjectRecord           `json:"project,omitempty"`
	Application *ApplicationRecord       `json:"application,omitempty"`
	Management  ManagementRecord         `json:"management"`
	Observation ObservationRecord        `json:"observation"`
	Preferences ServicePreferencesRecord `json:"preferences"`
	Staleness   StalenessRecord          `json:"staleness"`
	Route       *RouteRecord             `json:"route,omitempty"`
}

func inventoryEventDigest(document ScanDocument) [32]byte {
	identities := make([]serviceEventIdentity, 0, len(document.Services))
	for _, service := range document.Services {
		observation := service.Observation
		observation.ProbedAt = ""
		identities = append(identities, serviceEventIdentity{
			ID: service.ID, LogicalID: service.LogicalID, Listener: service.Listener,
			Process: service.Process, Project: service.Project, Application: service.Application,
			Management: service.Management, Observation: observation,
			Preferences: service.Preferences, Staleness: service.Staleness, Route: service.Route,
		})
	}
	encoded, _ := json.Marshal(identities)
	return sha256.Sum256(encoded)
}

func (server *coreServer) scanFreshLocked(target *probeTarget) (ScanDocument, error) {
	document, err := scanServicesWithProbe(target)
	if err != nil {
		return ScanDocument{}, err
	}
	if err := server.state.apply(&document); err != nil {
		return ScanDocument{}, err
	}
	server.routes.attach(&document)
	server.cachedScan = document
	server.cachedScanAt = time.Now()
	return document, nil
}

func (server *coreServer) scan() (ScanDocument, error) {
	server.scanMutex.Lock()
	defer server.scanMutex.Unlock()
	if !server.cachedScanAt.IsZero() && time.Since(server.cachedScanAt) < time.Second {
		return server.cachedScan, nil
	}
	return server.scanFreshLocked(nil)
}

func (server *coreServer) scanFresh() (ScanDocument, error) {
	return server.scanWithProbe(nil)
}

func (server *coreServer) scanWithProbe(target *probeTarget) (ScanDocument, error) {
	server.scanMutex.Lock()
	defer server.scanMutex.Unlock()
	return server.scanFreshLocked(target)
}

func (server *coreServer) invalidateScan() {
	server.scanMutex.Lock()
	server.cachedScanAt = time.Time{}
	server.scanMutex.Unlock()
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, status int, err error) {
	writeJSON(response, status, map[string]any{"error": err.Error(), "status": status})
}

func (server *coreServer) apiHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, map[string]any{"status": "ok", "schemaVersion": 1, "instanceToken": server.instanceToken})
	})
	mux.HandleFunc("GET /v1/capabilities", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, map[string]any{
			"schemaVersion":           1,
			"version":                 version,
			"runtime":                 "self-contained-go-binary",
			"apiVersions":             []string{"v1"},
			"implementedCapabilities": []string{"health", "services", "events", "preferences", "routes", "reverse-proxy", "portless-public-urls", "safe-stop", "force-stop", "reprobe"},
			"selectedProxyEngine":     "net/http/httputil.ReverseProxy",
			"privileges":              "current-user-unprivileged",
		})
	})
	mux.HandleFunc("GET /v1/services", func(response http.ResponseWriter, _ *http.Request) {
		document, err := server.scan()
		if err != nil {
			writeError(response, http.StatusInternalServerError, err)
			return
		}
		writeJSON(response, http.StatusOK, document)
	})
	mux.HandleFunc("GET /v1/services/{id}", func(response http.ResponseWriter, request *http.Request) {
		document, err := server.scan()
		if err != nil {
			writeError(response, http.StatusInternalServerError, err)
			return
		}
		for _, service := range document.Services {
			if service.ID == request.PathValue("id") {
				writeJSON(response, http.StatusOK, service)
				return
			}
		}
		writeError(response, http.StatusNotFound, errors.New("service no longer exists"))
	})
	mux.HandleFunc("GET /v1/events", func(response http.ResponseWriter, request *http.Request) {
		flusher, ok := response.(http.Flusher)
		if !ok {
			writeError(response, http.StatusInternalServerError, errors.New("streaming is unavailable"))
			return
		}
		response.Header().Set("Content-Type", "text/event-stream")
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("Connection", "keep-alive")
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		var previous [32]byte
		for {
			document, err := server.scan()
			if err != nil {
				encoded, _ := json.Marshal(map[string]string{"error": err.Error()})
				_, _ = fmt.Fprintf(response, "event: error\ndata: %s\n\n", encoded)
				flusher.Flush()
			} else {
				encoded, _ := json.Marshal(document)
				digest := inventoryEventDigest(document)
				if digest != previous {
					_, _ = fmt.Fprintf(response, "event: inventory\ndata: %s\n\n", encoded)
					flusher.Flush()
					previous = digest
				}
			}
			select {
			case <-request.Context().Done():
				return
			case <-ticker.C:
			}
		}
	})
	mux.HandleFunc("PATCH /v1/services/{logicalId}/preferences", func(response http.ResponseWriter, request *http.Request) {
		var patch servicePreferencesPatch
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&patch); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid preferences: %w", err))
			return
		}
		preferences, err := server.state.updatePreferences(request.PathValue("logicalId"), patch)
		if err != nil {
			writeError(response, http.StatusNotFound, err)
			return
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, preferences)
	})
	mux.HandleFunc("GET /v1/routes", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, map[string]any{"schemaVersion": 1, "routes": server.routes.list()})
	})
	mux.HandleFunc("PUT /v1/settings/public-port", func(response http.ResponseWriter, request *http.Request) {
		var mutation struct {
			Port int `json:"port"`
		}
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&mutation); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid public port: %w", err))
			return
		}
		if err := server.routes.setPublicPort(mutation.Port); err != nil {
			writeError(response, http.StatusBadRequest, err)
			return
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, map[string]any{
			"schemaVersion": 1,
			"port":          server.routes.currentPublicPort(),
			"portless":      server.routes.currentPublicPort() == 80,
		})
	})
	mux.HandleFunc("PUT /v1/routes/{alias}", func(response http.ResponseWriter, request *http.Request) {
		var mutation struct {
			RouteRecord
			PreviousAlias string `json:"previousAlias,omitempty"`
		}
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&mutation); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid route: %w", err))
			return
		}
		document, scanError := server.scanFresh()
		if scanError != nil {
			writeError(response, http.StatusServiceUnavailable, scanError)
			return
		}
		if mutation.LogicalServiceID == "" && mutation.ProjectRoot == "" && mutation.ApplicationRoot == "" {
			if !inferRouteOwner(&mutation.RouteRecord, document) {
				writeError(response, http.StatusConflict, errors.New("listener is offline or has multiple owners; refresh and try again"))
				return
			}
		}
		if !routeHasUniqueListener(mutation.RouteRecord, document) {
			writeError(response, http.StatusConflict, errors.New("service is offline or its listener is ambiguous; refresh and try again"))
			return
		}
		route, err := server.routes.put(request.PathValue("alias"), mutation.RouteRecord, mutation.PreviousAlias)
		if err != nil {
			writeError(response, http.StatusConflict, err)
			return
		}
		server.routes.attach(&document)
		if resolved, ok := server.routes.getResolved(route.Alias); ok {
			route = resolved.route
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, route)
	})
	mux.HandleFunc("DELETE /v1/routes/{alias}", func(response http.ResponseWriter, request *http.Request) {
		if err := server.routes.remove(request.PathValue("alias")); err != nil {
			writeError(response, http.StatusNotFound, err)
			return
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, map[string]any{"alias": request.PathValue("alias"), "removed": true})
	})
	mux.HandleFunc("POST /v1/services/{id}/reprobe", func(response http.ResponseWriter, request *http.Request) {
		target := probeTarget{ID: request.PathValue("id")}
		if err := json.NewDecoder(io.LimitReader(request.Body, 4096)).Decode(&target); err != nil || target.Started == "" || target.LogicalID == "" {
			writeError(response, http.StatusBadRequest, errors.New("service identity is required"))
			return
		}
		document, err := server.scanWithProbe(&target)
		if err != nil {
			writeError(response, http.StatusInternalServerError, err)
			return
		}
		for _, service := range document.Services {
			if target.matches(service.ID, service.LogicalID, service.Process) {
				writeJSON(response, http.StatusOK, service)
				return
			}
		}
		writeError(response, http.StatusConflict, errors.New("service changed or disappeared"))
	})
	mux.HandleFunc("POST /v1/services/{id}/stop-plan", func(response http.ResponseWriter, request *http.Request) {
		plan, err := server.stops.createPlan(request.PathValue("id"))
		if err != nil {
			writeError(response, http.StatusNotFound, err)
			return
		}
		writeJSON(response, http.StatusOK, plan)
	})
	mux.HandleFunc("POST /v1/services/{id}/graceful-stop", func(response http.ResponseWriter, request *http.Request) {
		var mutation struct {
			PlanToken      string  `json:"planToken"`
			TimeoutSeconds float64 `json:"timeoutSeconds"`
		}
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&mutation); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid stop request: %w", err))
			return
		}
		if mutation.PlanToken == "" {
			writeError(response, http.StatusBadRequest, fmt.Errorf("planToken is required"))
			return
		}
		result, err := server.stops.gracefulStop(request.PathValue("id"), mutation.PlanToken, mutation.TimeoutSeconds)
		if err != nil {
			writeError(response, http.StatusConflict, err)
			return
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, result)
	})
	mux.HandleFunc("POST /v1/services/{id}/force-stop-plan", func(response http.ResponseWriter, request *http.Request) {
		var mutation struct {
			GracefulAttemptToken string `json:"gracefulAttemptToken"`
		}
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&mutation); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid force plan request: %w", err))
			return
		}
		plan, err := server.stops.createForcePlan(request.PathValue("id"), mutation.GracefulAttemptToken)
		if err != nil {
			writeError(response, http.StatusConflict, err)
			return
		}
		writeJSON(response, http.StatusOK, plan)
	})
	mux.HandleFunc("POST /v1/services/{id}/force-stop", func(response http.ResponseWriter, request *http.Request) {
		var mutation struct {
			PlanToken string `json:"planToken"`
		}
		if err := json.NewDecoder(io.LimitReader(request.Body, 64*1024)).Decode(&mutation); err != nil {
			writeError(response, http.StatusBadRequest, fmt.Errorf("invalid force stop request: %w", err))
			return
		}
		result, err := server.stops.forceStop(request.PathValue("id"), mutation.PlanToken)
		if err != nil {
			writeError(response, http.StatusConflict, err)
			return
		}
		server.invalidateScan()
		writeJSON(response, http.StatusOK, result)
	})
	return mux
}

func inferRouteOwner(route *RouteRecord, document ScanDocument) bool {
	var owner *ServiceRecord
	for index := range document.Services {
		service := &document.Services[index]
		if service.Listener.Port != route.Port {
			continue
		}
		if owner != nil && (owner.LogicalID != service.LogicalID || owner.Process.PID != service.Process.PID) {
			return false
		}
		owner = service
	}
	if owner == nil {
		return false
	}
	route.LogicalServiceID = owner.LogicalID
	if owner.Project != nil {
		route.ProjectRoot = owner.Project.Root
	}
	if owner.Application != nil {
		route.ApplicationRoot = owner.Application.Root
	}
	return true
}

func aliasFromHost(value string) string {
	host := value
	if parsedHost, _, err := net.SplitHostPort(value); err == nil {
		host = parsedHost
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if !strings.HasSuffix(host, ".localhost") {
		return ""
	}
	alias := strings.TrimSuffix(host, ".localhost")
	if strings.Contains(alias, ".") {
		return ""
	}
	return alias
}

func routeHasUniqueListener(route RouteRecord, document ScanDocument) bool {
	pid, port, count := 0, 0, 0
	for _, service := range document.Services {
		match := route.LogicalServiceID != "" && route.LogicalServiceID == service.LogicalID
		if !match && route.LogicalServiceID == "" && (route.ProjectRoot != "" || route.ApplicationRoot != "") {
			projectRoot, applicationRoot := "", ""
			if service.Project != nil {
				projectRoot = service.Project.Root
			}
			if service.Application != nil {
				applicationRoot = service.Application.Root
			}
			match = route.Port == service.Listener.Port && route.ProjectRoot == projectRoot && route.ApplicationRoot == applicationRoot
		}
		if !match {
			continue
		}
		if count > 0 && (pid != service.Process.PID || port != service.Listener.Port) {
			return false
		}
		pid, port = service.Process.PID, service.Listener.Port
		count++
	}
	return count > 0
}

var diagnosticPage = template.Must(template.New("diagnostic").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>{{.Title}}</title>
<style>body{font:15px -apple-system,BlinkMacSystemFont,sans-serif;max-width:620px;margin:12vh auto;padding:0 24px;color:#202124}code{background:#f2f3f5;padding:2px 5px;border-radius:5px}p{line-height:1.55;color:#5f6368}</style></head>
<body><h1>{{.Title}}</h1><p>{{.Message}}</p><p>Port Tools kept the local name; start the upstream service and reload this page.</p></body></html>`))

func diagnostic(response http.ResponseWriter, status int, title, message string) {
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.WriteHeader(status)
	_ = diagnosticPage.Execute(response, map[string]string{"Title": title, "Message": message})
}

func (server *coreServer) proxyHandler() http.Handler {
	newTransport := func(insecure bool) *http.Transport {
		return &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			DialContext:       (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			ForceAttemptHTTP2: true,
			DisableKeepAlives: true,
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: insecure, MinVersion: tls.VersionTLS12},
		}
	}
	verifiedTransport := newTransport(false)
	insecureTransport := newTransport(true)
	pidAlive := func(pid int) bool {
		if pid <= 0 {
			return false
		}
		err := syscall.Kill(pid, 0)
		return err == nil || errors.Is(err, syscall.EPERM)
	}

	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		alias := aliasFromHost(request.Host)
		if alias == "" {
			diagnostic(response, http.StatusNotFound, "Unknown local name", "Use an <alias>.localhost address created by Port Tools.")
			return
		}
		resolved, ok := server.routes.getResolved(alias)
		if (!ok || !pidAlive(resolved.pid)) && server.state != nil {
			if _, exists := server.routes.get(alias); exists {
				_, _ = server.scan()
				resolved, ok = server.routes.getResolved(alias)
			}
		}
		if !ok {
			if _, exists := server.routes.get(alias); exists {
				diagnostic(response, http.StatusServiceUnavailable, "Original service unavailable", fmt.Sprintf("%s.localhost is saved, but its original listener is offline or cannot be identified uniquely.", alias))
			} else {
				diagnostic(response, http.StatusNotFound, "Alias not configured", fmt.Sprintf("%s.localhost has no saved route.", alias))
			}
			return
		}
		if !pidAlive(resolved.pid) {
			diagnostic(response, http.StatusServiceUnavailable, "Original service unavailable", "The original process stopped. Wait for the next scan or refresh Port Tools after restarting it.")
			return
		}
		route := resolved.route
		target, _ := url.Parse(route.Scheme + "://" + net.JoinHostPort(route.Address, strconv.Itoa(route.Port)))
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.FlushInterval = -1
		originalDirector := proxy.Director
		proxy.Director = func(upstream *http.Request) {
			originalHost := upstream.Host
			originalDirector(upstream)
			if route.HostMode == "preserve" {
				upstream.Host = originalHost
			} else {
				upstream.Host = target.Host
			}
			upstream.Header.Set("X-Forwarded-Host", originalHost)
		}
		if route.TLSPolicy == "insecure-local" {
			proxy.Transport = insecureTransport
		} else {
			proxy.Transport = verifiedTransport
		}
		proxy.ErrorHandler = func(response http.ResponseWriter, _ *http.Request, err error) {
			diagnostic(response, http.StatusBadGateway, "Local app unavailable", fmt.Sprintf("%s.localhost could not reach %s (%s).", alias, target.Host, err.Error()))
		}
		proxy.ServeHTTP(response, request)
	})
}

func prepareUnixSocket(socketPath string) error {
	info, err := os.Stat(socketPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return errors.New("refusing to replace a non-socket file at the Unix socket path")
	}
	connection, dialError := net.DialTimeout("unix", socketPath, 200*time.Millisecond)
	if dialError == nil {
		_ = connection.Close()
		return errors.New("another Port Tools core already owns the Unix socket")
	}
	currentInfo, statError := os.Stat(socketPath)
	if statError != nil {
		return statError
	}
	if !os.SameFile(info, currentInfo) {
		return errors.New("Unix socket changed while checking ownership")
	}
	return os.Remove(socketPath)
}

func serveCore(socketPath, statePath, proxyAddress string, parentPID int, instanceToken string) error {
	log.SetOutput(&filteredLogWriter{target: os.Stderr})
	defer log.SetOutput(os.Stderr)

	if err := os.MkdirAll(filepathDir(socketPath), 0o700); err != nil {
		return err
	}
	if err := prepareUnixSocket(socketPath); err != nil {
		return err
	}
	apiListener, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}
	defer apiListener.Close()
	socketInfo, err := os.Stat(socketPath)
	if err != nil {
		return err
	}
	defer removeSocketIfOwned(socketPath, socketInfo)
	if err := os.Chmod(socketPath, 0o600); err != nil {
		return err
	}

	proxyListener, err := net.Listen("tcp4", proxyAddress)
	if err != nil {
		return fmt.Errorf("start local route proxy: %w", err)
	}
	defer proxyListener.Close()
	proxyPort := proxyListener.Addr().(*net.TCPAddr).Port
	proxyListeners := []net.Listener{proxyListener}
	if host, _, splitError := net.SplitHostPort(proxyAddress); splitError == nil && host == "127.0.0.1" {
		ipv6Listener, ipv6Error := net.Listen("tcp6", fmt.Sprintf("[::1]:%d", proxyPort))
		if ipv6Error != nil {
			return fmt.Errorf("start IPv6 loopback route proxy: %w", ipv6Error)
		}
		defer ipv6Listener.Close()
		proxyListeners = append(proxyListeners, ipv6Listener)
	}
	routes, err := newRouteManager(statePath, proxyPort)
	if err != nil {
		return err
	}
	state, err := newInventoryStateManager(filepath.Join(filepath.Dir(statePath), "inventory.json"))
	if err != nil {
		return err
	}
	stops := newStopManager()
	server := &coreServer{routes: routes, state: state, stops: stops, instanceToken: instanceToken}
	stops.scan = server.scanFresh
	apiHTTP := &http.Server{Handler: server.apiHandler()}
	proxyHTTP := &http.Server{Handler: server.proxyHandler()}
	contextValue, cancel := context.WithCancel(context.Background())
	defer cancel()
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(interrupts)
	go func() {
		select {
		case <-contextValue.Done():
		case <-interrupts:
			cancel()
		}
	}()
	if parentPID > 1 {
		go monitorParentPortable(contextValue, parentPID, cancel)
	}
	errorsChannel := make(chan error, 1+len(proxyListeners))
	go func() { errorsChannel <- apiHTTP.Serve(apiListener) }()
	for _, listener := range proxyListeners {
		listener := listener
		go func() { errorsChannel <- proxyHTTP.Serve(listener) }()
	}
	select {
	case <-contextValue.Done():
	case err := <-errorsChannel:
		if err != nil && err != http.ErrServerClosed {
			cancel()
			return err
		}
	}
	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()
	_ = apiHTTP.Shutdown(shutdownContext)
	_ = proxyHTTP.Shutdown(shutdownContext)
	_ = state.flush()
	return nil
}

func removeSocketIfOwned(socketPath string, ownedInfo os.FileInfo) {
	currentInfo, err := os.Stat(socketPath)
	if err == nil && os.SameFile(ownedInfo, currentInfo) {
		_ = os.Remove(socketPath)
	}
}

func filepathDir(path string) string {
	index := strings.LastIndex(path, string(os.PathSeparator))
	if index <= 0 {
		return "."
	}
	return path[:index]
}

func isParentAlive(parentPID, initialPPID int) bool {
	if parentPID <= 1 {
		return true
	}
	if initialPPID == parentPID && os.Getppid() != parentPID {
		return false
	}
	err := syscall.Kill(parentPID, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func monitorParentPortable(contextValue context.Context, parentPID int, cancel context.CancelFunc) {
	initialPPID := os.Getppid()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-contextValue.Done():
			return
		case <-ticker.C:
			if !isParentAlive(parentPID, initialPPID) {
				cancel()
				return
			}
		}
	}
}
