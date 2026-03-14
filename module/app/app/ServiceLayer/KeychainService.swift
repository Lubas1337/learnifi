//
//  KeychainService.swift
//  app
//

import Foundation
import Security

final class KeychainService {

    static let shared = KeychainService()

    private let service: String

    init(service: String = Bundle.main.bundleIdentifier ?? "com.app.keychain") {
        self.service = service
    }

    // MARK: - Token Convenience

    private enum Keys {
        static let accessToken = "auth_access_token"
        static let refreshToken = "auth_refresh_token"
    }

    var accessToken: String? {
        get { load(for: Keys.accessToken) }
        set {
            if let newValue {
                try? save(newValue, for: Keys.accessToken)
            } else {
                delete(for: Keys.accessToken)
            }
        }
    }

    var refreshToken: String? {
        get { load(for: Keys.refreshToken) }
        set {
            if let newValue {
                try? save(newValue, for: Keys.refreshToken)
            } else {
                delete(for: Keys.refreshToken)
            }
        }
    }

    var isLoggedIn: Bool {
        accessToken != nil
    }

    func clearAll() {
        delete(for: Keys.accessToken)
        delete(for: Keys.refreshToken)
    }

    // MARK: - Generic CRUD

    func save(_ value: String, for key: String) throws {
        guard let data = value.data(using: .utf8) else { return }

        // Удаляем старое значение если есть
        delete(for: key)

        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: key,
            kSecValueData as String: data,
            kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlock
        ]

        let status = SecItemAdd(query as CFDictionary, nil)
        guard status == errSecSuccess else {
            throw KeychainError.saveFailed(status)
        }
    }

    func load(for key: String) -> String? {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: key,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne
        ]

        var result: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &result)

        guard status == errSecSuccess,
              let data = result as? Data,
              let value = String(data: data, encoding: .utf8) else {
            return nil
        }

        return value
    }

    func delete(for key: String) {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: key
        ]

        SecItemDelete(query as CFDictionary)
    }
}

// MARK: - KeychainError

enum KeychainError: LocalizedError {
    case saveFailed(OSStatus)

    var errorDescription: String? {
        switch self {
        case .saveFailed(let status):
            return "Keychain save failed with status: \(status)"
        }
    }
}
