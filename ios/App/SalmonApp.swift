import SwiftUI
import Foundation

struct Health: Decodable {
    let status: String

    static func check(_ url: URL) async throws -> Bool {
        let request = URLRequest(url: url.appendingPathComponent("v1/health"), timeoutInterval: 5)
        let (data, response) = try await URLSession.shared.data(for: request)
        guard (response as? HTTPURLResponse)?.statusCode == 200 else { return false }
        return try JSONDecoder().decode(Self.self, from: data).status == "ok"
    }
}

@main
struct SalmonApp: App {
    var body: some Scene {
        WindowGroup { ConnectionView() }
    }
}

struct ConnectionView: View {
    @State private var message = "Связь с сервером ещё не проверялась"
    @State private var busy = false

    var body: some View {
        VStack(spacing: 24) {
            Image(systemName: "fish.fill").font(.system(size: 60)).foregroundStyle(.orange)
            Text("Salmon").font(.largeTitle.bold())
            Text(message).multilineTextAlignment(.center)
            Button("Проверить соединение") {
                Task { await check() }
            }.buttonStyle(.borderedProminent).disabled(busy)
        }.padding()
    }

    @MainActor private func check() async {
        #if targetEnvironment(simulator) && DEBUG
        let fallback = "http://localhost:8080"
        #else
        let fallback = Bundle.main.object(forInfoDictionaryKey: "SalmonAPIURL") as? String ?? ""
        #endif
        let address = ProcessInfo.processInfo.environment["SALMON_API_URL"] ?? fallback
        guard let url = URL(string: address), url.host != nil,
              url.scheme == "https" || address == "http://localhost:8080" && address == fallback else {
            message = "Укажите HTTPS-адрес в SALMON_API_URL"
            return
        }
        busy = true
        defer { busy = false }
        message = "Проверяем соединение…"
        do {
            message = try await Health.check(url) ? "Сервер доступен" : "Сервер вернул ошибку"
        } catch {
            message = "Не удалось проверить соединение"
        }
    }
}
