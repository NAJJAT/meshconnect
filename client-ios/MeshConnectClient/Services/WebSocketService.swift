import Foundation
import UIKit

class WebSocketService: NSObject {
    static let shared = WebSocketService()

    private let serverURL = "wss://YOUR_VPS_IP:443/ws"
    private var webSocketTask: URLSessionWebSocketTask?
    private var session: URLSession!
    private var pingTimer: Timer?

    var isConnected = false
    var onCommandReceived: ((String, [String: Any]) -> Void)?

    private override init() {
        super.init()
        let config = URLSessionConfiguration.default
        config.timeoutIntervalForRequest = 30
        config.timeoutIntervalForResource = 300
        config.waitsForConnectivity = true
        session = URLSession(configuration: config, delegate: self, delegateQueue: .main)
    }

    func connect() {
        guard let url = URL(string: serverURL) else {
            print("Invalid WebSocket URL")
            return
        }

        disconnect()
        webSocketTask = session.webSocketTask(with: URLRequest(url: url))
        webSocketTask?.resume()
        isConnected = true
        sendDeviceInfo()
        receiveMessage()
        startPing()
    }

    func disconnect() {
        isConnected = false
        pingTimer?.invalidate()
        webSocketTask?.cancel(with: .goingAway, reason: nil)
        webSocketTask = nil
    }

    func sendMessage(_ data: [String: Any]) {
        guard isConnected else { return }

        do {
            let jsonData = try JSONSerialization.data(withJSONObject: data)
            webSocketTask?.send(.data(jsonData)) { [weak self] error in
                if let error = error {
                    print("Send failed: \(error)")
                    self?.isConnected = false
                }
            }
        } catch {
            print("JSON encode failed: \(error)")
        }
    }

    func sendDeviceInfo() {
        sendMessage([
            "type": "device_info",
            "device_name": UIDevice.current.name,
            "device_os": "ios",
            "os_version": UIDevice.current.systemVersion,
            "model": UIDevice.current.model,
            "identifier": UIDevice.current.identifierForVendor?.uuidString ?? UUID().uuidString
        ])
    }

    func sendHeartbeat(completion: @escaping (Bool) -> Void) {
        sendMessage([
            "type": "ping",
            "timestamp": Date().timeIntervalSince1970
        ])
        completion(true)
    }

    func sendCommandResult(_ type: String, data: Any) {
        sendMessage([
            "type": "\(type)_result",
            "data": data
        ])
    }

    private func receiveMessage() {
        webSocketTask?.receive { [weak self] result in
            switch result {
            case .success(let message):
                switch message {
                case .string(let text):
                    self?.handleTextMessage(text)
                case .data(let data):
                    self?.handleDataMessage(data)
                @unknown default:
                    break
                }
                self?.receiveMessage()
            case .failure(let error):
                print("Receive failed: \(error)")
                self?.isConnected = false
            }
        }
    }

    private func handleTextMessage(_ text: String) {
        guard let data = text.data(using: .utf8),
              let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let type = json["type"] as? String else {
            return
        }
        onCommandReceived?(type, json)
    }

    private func handleDataMessage(_ data: Data) {
        print("Received binary data: \(data.count) bytes")
    }

    private func startPing() {
        pingTimer = Timer.scheduledTimer(withTimeInterval: 30, repeats: true) { [weak self] _ in
            self?.webSocketTask?.sendPing { error in
                if let error = error {
                    print("Ping failed: \(error)")
                    self?.isConnected = false
                }
            }
        }
    }
}

extension WebSocketService: URLSessionWebSocketDelegate {
    func urlSession(
        _ session: URLSession,
        webSocketTask: URLSessionWebSocketTask,
        didOpenWithProtocol protocol: String?
    ) {
        print("WebSocket opened")
    }

    func urlSession(
        _ session: URLSession,
        webSocketTask: URLSessionWebSocketTask,
        didCloseWith closeCode: URLSessionWebSocketTask.CloseCode,
        reason: Data?
    ) {
        print("WebSocket closed: \(closeCode)")
        isConnected = false
    }
}
