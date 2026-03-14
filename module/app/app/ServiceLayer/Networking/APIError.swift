//
//  APIError.swift
//  app
//

import Foundation

enum APIError: LocalizedError {
    case network(URLError)
    case decoding(Error)
    case httpError(statusCode: Int, message: String)
    case unauthorized
    case unknown(Error)

    var errorDescription: String? {
        switch self {
        case .network(let error):
            return error.localizedDescription
        case .decoding:
            return "Failed to parse server response"
        case .httpError(_, let message):
            return message
        case .unauthorized:
            return "Authentication required"
        case .unknown(let error):
            return error.localizedDescription
        }
    }

    var isUnauthorized: Bool {
        if case .unauthorized = self { return true }
        return false
    }
}
