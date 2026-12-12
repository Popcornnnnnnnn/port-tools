import Combine
import Foundation

@MainActor
final class InventoryStore: ObservableObject {
    @Published private(set) var document: ScanDocument?
    @Published private(set) var isRefreshing = false
    @Published private(set) var errorMessage: String?
    @Published private(set) var stopPlanLoadingServiceID: String?

    @Published private(set) var reprobeServiceID: String?

    private let provider: InventoryProviding = BundledGoInventoryProvider()
    private var lastLoggedListenerCount: Int?
    private var refreshPendingAfterMutation = false

    func refresh(silent: Bool = false) {
        guard !isRefreshing else { return }
        isRefreshing = true
        let provider = provider
        DispatchQueue.global(qos: silent ? .utility : .userInitiated).async {
            let result = Result { try provider.scan() }
            DispatchQueue.main.async {
                if self.refreshPendingAfterMutation {
                    // This scan began before the mutation completed. Never publish its stale result.
                    self.refreshPendingAfterMutation = false
                    self.isRefreshing = false
                    self.refresh()
                    return
                }
                switch result {
                case .success(let document):
                    self.document = document
                    self.errorMessage = nil
                    if !silent || self.lastLoggedListenerCount != document.services.count {
                        NSLog("Port Tools scan loaded %d listeners", document.services.count)
                        self.lastLoggedListenerCount = document.services.count
                    }
                case .failure(let error):
                    self.lastLoggedListenerCount = nil
                    self.errorMessage = error.localizedDescription
                    NSLog("Port Tools scan failed: %@", error.localizedDescription)
                }
                self.isRefreshing = false
            }
        }
    }

    func assignAlias(_ alias: String, to service: ServiceRecord, completion: @escaping (Result<RouteRecord, Error>) -> Void) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.assignAlias(alias, to: service) }
            DispatchQueue.main.async {
                completion(result)
                if case .success = result { self.refreshAfterMutation() }
            }
        }
    }

    func removeAlias(_ alias: String, completion: @escaping (Result<Void, Error>) -> Void) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.removeAlias(alias) }
            DispatchQueue.main.async {
                completion(result)
                if case .success = result { self.refreshAfterMutation() }
            }
        }
    }

    func stopPlan(for service: ServiceRecord, completion: @escaping (Result<StopPlanRecord, Error>) -> Void) {
        guard stopPlanLoadingServiceID == nil else { return }
        stopPlanLoadingServiceID = service.id
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.stopPlan(for: service) }
            DispatchQueue.main.async {
                self.stopPlanLoadingServiceID = nil
                completion(result)
            }
        }
    }

    private func refreshAfterStop(_ service: ServiceRecord, released: Bool) {
        if released, let document {
            // Remove only the confirmed instance. A replacement may already own the port.
            let remaining = document.services.filter {
                $0.id != service.id || $0.process.started != service.process.started
            }
            self.document = ScanDocument(generatedAt: document.generatedAt, services: remaining)
        }
        refreshAfterMutation()
    }

    func reprobe(_ service: ServiceRecord, completion: @escaping (Result<ServiceRecord, Error>) -> Void) {
        guard reprobeServiceID == nil else { return }
        reprobeServiceID = service.id
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.reprobe(service) }
            DispatchQueue.main.async {
                self.reprobeServiceID = nil
                self.refreshAfterMutation()
                completion(result)
            }
        }
    }

    private func refreshAfterMutation() {
        if isRefreshing {
            refreshPendingAfterMutation = true
        } else {
            refresh()
        }
    }

    func gracefulStop(
        _ service: ServiceRecord,
        planToken: String,
        completion: @escaping (Result<GracefulStopResult, Error>) -> Void
    ) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.gracefulStop(service, planToken: planToken) }
            DispatchQueue.main.async {
                if case .success(let stop) = result {
                    self.refreshAfterStop(service, released: stop.success && stop.listenersReleased)
                }
                completion(result)
            }
        }
    }

    func updatePreferences(
        _ service: ServiceRecord,
        patch: [String: Any],
        completion: @escaping (Result<Void, Error>) -> Void
    ) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.updatePreferences(service, patch: patch) }
            DispatchQueue.main.async {
                completion(result)
                if case .success = result { self.refreshAfterMutation() }
            }
        }
    }

    func forceStopPlan(
        _ service: ServiceRecord,
        gracefulAttemptToken: String,
        completion: @escaping (Result<ForceStopPlanRecord, Error>) -> Void
    ) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.forceStopPlan(service, gracefulAttemptToken: gracefulAttemptToken) }
            DispatchQueue.main.async { completion(result) }
        }
    }

    func forceStop(
        _ service: ServiceRecord,
        planToken: String,
        completion: @escaping (Result<ForceStopResult, Error>) -> Void
    ) {
        let provider = provider
        DispatchQueue.global(qos: .userInitiated).async {
            let result = Result { try provider.forceStop(service, planToken: planToken) }
            DispatchQueue.main.async {
                if case .success(let stop) = result {
                    self.refreshAfterStop(service, released: stop.success && stop.listenersReleased)
                }
                completion(result)
            }
        }
    }
}
