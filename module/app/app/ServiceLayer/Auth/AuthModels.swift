//
//  AuthModels.swift
//  app
//

import Foundation

// MARK: - Requests

struct LoginRequest: Encodable {
    let email: String
    let password: String
}

struct RegisterRequest: Encodable {
    let email: String
    let password: String
}

struct RefreshRequest: Encodable {
    let refreshToken: String
}

struct ForgotPasswordRequest: Encodable {
    let email: String
}

struct ResetPasswordRequest: Encodable {
    let token: String
    let newPassword: String
}

// MARK: - Responses

struct TokenPairResponse: Decodable {
    let accessToken: String
    let refreshToken: String
    let expiresIn: Int
}

struct UserResponse: Decodable {
    let id: String
    let email: String
    let role: String
    let emailVerified: Bool
    let provider: String
    let createdAt: Date
    let updatedAt: Date
}

struct MessageResponse: Decodable {
    let message: String
}
