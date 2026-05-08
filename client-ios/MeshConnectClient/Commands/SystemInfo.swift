import UIKit
import Darwin

class SystemInfo {
    static func getSystemInfo() -> [String: Any] {
        [
            "device": [
                "name": UIDevice.current.name,
                "model": UIDevice.current.model,
                "system_name": UIDevice.current.systemName,
                "system_version": UIDevice.current.systemVersion,
                "identifier": UIDevice.current.identifierForVendor?.uuidString ?? "unknown"
            ],
            "cpu": getCPUInfo(),
            "storage": FileService.shared.getAvailableStorage(),
            "battery": getBatteryInfo()
        ]
    }

    private static func getCPUInfo() -> [String: Any] {
        var size = MemoryLayout<Int>.size
        var cpuCount = 0
        sysctlbyname("hw.ncpu", &cpuCount, &size, nil, 0)
        return [
            "cores": cpuCount,
            "architecture": "arm64"
        ]
    }

    private static func getBatteryInfo() -> [String: Any] {
        UIDevice.current.isBatteryMonitoringEnabled = true
        return [
            "level": UIDevice.current.batteryLevel * 100,
            "charging": UIDevice.current.batteryState == .charging,
            "state": getBatteryState()
        ]
    }

    private static func getBatteryState() -> String {
        switch UIDevice.current.batteryState {
        case .charging: return "charging"
        case .full: return "full"
        case .unplugged: return "unplugged"
        default: return "unknown"
        }
    }
}
