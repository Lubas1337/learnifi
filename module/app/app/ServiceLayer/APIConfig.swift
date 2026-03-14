//
//  APIConfig.swift
//  app
//

import Foundation

enum APIConfig {
    #if DEBUG
    static let baseURL = URL(string: "http://localhost:8080")!
    #else
    static let baseURL = URL(string: "https://api.production.com")!
    #endif
}
