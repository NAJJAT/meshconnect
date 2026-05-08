import Foundation

class FileService {
    static let shared = FileService()

    private var documentsDirectory: URL {
        FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
    }

    func listFiles(at path: String) -> [[String: Any]] {
        let directoryURL = path == "/" || path.isEmpty ? documentsDirectory : URL(fileURLWithPath: path)

        guard let contents = try? FileManager.default.contentsOfDirectory(
            at: directoryURL,
            includingPropertiesForKeys: [.fileSizeKey, .isDirectoryKey],
            options: .skipsHiddenFiles
        ) else {
            return []
        }

        return contents.map { url in
            let values = try? url.resourceValues(forKeys: [.fileSizeKey, .isDirectoryKey])
            return [
                "name": url.lastPathComponent,
                "path": url.path,
                "size": values?.fileSize ?? 0,
                "is_dir": values?.isDirectory ?? false,
                "mod_time": getModificationDate(for: url)
            ]
        }
    }

    func readFile(at path: String) -> Data? {
        try? Data(contentsOf: URL(fileURLWithPath: path))
    }

    func getAvailableStorage() -> [String: Any] {
        guard let attributes = try? FileManager.default.attributesOfFileSystem(forPath: NSHomeDirectory()),
              let totalSize = attributes[.systemSize] as? Int64,
              let freeSize = attributes[.systemFreeSize] as? Int64 else {
            return [:]
        }
        return [
            "total": totalSize,
            "free": freeSize,
            "used": totalSize - freeSize
        ]
    }

    private func getModificationDate(for url: URL) -> String {
        guard let attributes = try? FileManager.default.attributesOfItem(atPath: url.path),
              let date = attributes[.modificationDate] as? Date else {
            return "Unknown"
        }
        let formatter = DateFormatter()
        formatter.dateFormat = "yyyy-MM-dd HH:mm:ss"
        return formatter.string(from: date)
    }
}
