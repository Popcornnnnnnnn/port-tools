import SwiftUI

func portToolsLocale(_ preference: String) -> Locale {
    preference == "system" ? .current : Locale(identifier: preference)
}

func portToolsString(_ key: String) -> String {
    let preference = UserDefaults.standard.string(forKey: "language") ?? "system"
    if preference == "en" { return key }
    guard preference != "system",
          let path = Bundle.main.path(forResource: preference, ofType: "lproj"),
          let bundle = Bundle(path: path)
    else { return NSLocalizedString(key, comment: "") }
    return bundle.localizedString(forKey: key, value: key, table: nil)
}

func portToolsAliasSaveError(_ error: Error) -> (message: String, detail: String?) {
    let detail = error.localizedDescription
    switch detail {
    case "alias already belongs to a different service":
        return (portToolsString("That alias is already assigned to another service."), nil)
    case "previous alias no longer exists", "previous alias belongs to a different service":
        return (portToolsString("The existing address changed. Refresh the inventory and try again."), nil)
    default:
        return (portToolsString("Could not save the local address. Try again."), detail)
    }
}

func portToolsStopIssue(_ reason: String?, fallback: String = "The service could not be stopped safely.") -> (message: String, detail: String?) {
    let key: String
    switch reason {
    case "Docker-published services must be managed through the container, not its daemon":
        key = "Docker manages this port. Stop the service in Docker Desktop or with Docker Compose."
    case "target is not owned by the current user", "current PID owner does not match the scanned owner":
        key = "This process belongs to another user or its owner could not be confirmed."
    case "target PID no longer exists", "service no longer exists",
         "target disappeared during final revalidation", "target disappeared before force-stop review",
         "target disappeared during force-stop revalidation":
        key = "The service is no longer running. Refresh the inventory to see the current state."
    case "PID identity changed since the service was scanned", "process command changed since the service was scanned",
         "target listener changed before the stop plan was created",
         "target process tree changed during final revalidation", "target process tree changed after graceful stop",
         "target process tree changed during force-stop revalidation":
        key = "The process or port changed. Refresh the inventory and review the stop plan again."
    case "target matches multiple Git projects":
        key = "Multiple projects match this process. Port Tools cannot safely choose one."
    case "target start time could not be verified":
        key = "Could not verify when the process started. Review the service again."
    case "target is a macOS system service":
        key = "This is a macOS system service and is protected."
    case "target command could not be verified without Git-project ownership":
        key = "Port Tools could not verify this process's command safely."
    case "target is a standalone process not linked to a Git repository; verify the command before stopping":
        key = "Not linked to a Git repository. Verify the command and PID below before stopping."
    case "target is managed by a user LaunchAgent; stopping will unload it via launchctl bootout so it does not restart automatically":
        key = "Managed by a user LaunchAgent. Stopping will unload it for this login session so it will not restart automatically."
    case "launchd target identity could not be verified":
        key = "Could not verify the LaunchAgent target safely. Refresh the inventory and try again."
    case "target process identity could not be verified":
        key = "Could not verify every process in this LaunchAgent tree safely. Review the service again."
    case "LaunchAgent was already unloaded, but its listener is still running":
        key = "The LaunchAgent was already unloaded, but its listener is still running. Refresh the inventory and try again."
    case "process exited, but a supervisor or parent process restarted a new listener on the same port":
        key = "The process exited, but a supervisor or parent process immediately restarted it on the same port."
    case "launchd manages this service and restarts it automatically":
        key = "launchd manages this service with KeepAlive, so stopping the process restarts it automatically. Unload the LaunchAgent to stop it."
    case "Port Tools cannot stop its own core process":
        key = "This process runs Port Tools and is protected."
    case "force stop is limited to unmanaged current-user processes":
        key = "Force stop is available only for processes you own and manage directly."
    case "force stop is refused because one or more related processes have ambiguous ownership":
        key = "Port Tools could not confirm who owns every related process."
    case "listeners were already released":
        key = "The ports are already free."
    case "stop plan token is invalid or already used", "stop plan token expired; review the service again",
         "graceful attempt token is invalid or already used", "graceful attempt expired; review the service again",
         "force-stop token is invalid or already used", "force-stop token expired; review the service again":
        key = "This stop review is no longer valid. Review the service again."
    default:
        if let reason, reason.hasPrefix("launchd manages this service and restarts it automatically: ") {
            let label = String(reason.dropFirst("launchd manages this service and restarts it automatically: ".count))
                .trimmingCharacters(in: .whitespacesAndNewlines)
            if !label.isEmpty {
                return (String(format: portToolsString("launchd manages this service (%@) with KeepAlive, so stopping the process restarts it automatically. Unload the LaunchAgent to stop it."), label), nil)
            }
            return (portToolsString("launchd manages this service with KeepAlive, so stopping the process restarts it automatically. Unload the LaunchAgent to stop it."), nil)
        }
        if let reason, reason.hasPrefix("target belongs to desktop application: ") {
            let appName = String(reason.dropFirst("target belongs to desktop application: ".count))
                .trimmingCharacters(in: .whitespacesAndNewlines)
            if !appName.isEmpty {
                return (String(format: portToolsString("This port belongs to the desktop app %@. Quit it from the app itself instead."), appName), nil)
            }
        }
        if reason?.hasPrefix("target appears to be a shared or system runtime: ") == true {
            key = "This process appears to be a shared or system service and is protected."
        } else if reason?.hasPrefix("permission denied while signalling PID ") == true {
            key = "macOS denied permission to stop this process."
        } else if reason?.hasPrefix("failed to unload LaunchAgent ") == true {
            key = "Could not unload this LaunchAgent."
        } else {
            key = fallback
        }
        return (portToolsString(key), reason)
    }
    return (portToolsString(key), nil)
}

struct LocalizedInventoryView: View {
    @ObservedObject var store: InventoryStore
    @AppStorage("language") private var language = "system"

    var body: some View {
        InventoryView(store: store)
            .environment(\.locale, portToolsLocale(language))
    }
}
