//
//  AuthServiceProtocol.swift
//  app
//

import Foundation

protocol AuthServiceProtocol {
    func login(email: String, password: String) async throws -> UserResponse
    func register(email: String, password: String) async throws -> UserResponse
    func refresh() async throws
    func logout() async throws
    func me() async throws -> UserResponse
    func forgotPassword(email: String) async throws
    func resetPassword(token: String, newPassword: String) async throws
}
