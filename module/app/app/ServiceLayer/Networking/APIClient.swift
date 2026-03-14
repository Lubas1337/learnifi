//
//  APIClient.swift
//  app
//

import Foundation

final class APIClient {

    static let shared = APIClient()

    private let session: URLSession
    private let encoder: JSONEncoder
    private let decoder: JSONDecoder

    init(session: URLSession = .shared) {
        self.session = session

        let encoder = JSONEncoder()
        encoder.keyEncodingStrategy = .convertToSnakeCase
        self.encoder = encoder

        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        decoder.dateDecodingStrategy = .iso8601
        self.decoder = decoder
    }

    /// Выполняет запрос и возвращает данные из envelope `{ success, data, error }`.
    func request<T: Decodable>(_ endpoint: APIEndpoint) async throws -> T {
        var urlRequest = try endpoint.urlRequest(baseURL: APIConfig.baseURL, encoder: encoder)

        if let token = KeychainService.shared.accessToken {
            urlRequest.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }

        let data: Data
        let response: URLResponse

        do {
            (data, response) = try await session.data(for: urlRequest)
        } catch let error as URLError {
            throw APIError.network(error)
        } catch {
            throw APIError.unknown(error)
        }

        guard let httpResponse = response as? HTTPURLResponse else {
            throw APIError.unknown(URLError(.badServerResponse))
        }

        if httpResponse.statusCode == 401 {
            throw APIError.unauthorized
        }

        let apiResponse: APIResponse<T>
        do {
            apiResponse = try decoder.decode(APIResponse<T>.self, from: data)
        } catch {
            throw APIError.decoding(error)
        }

        guard apiResponse.success, let result = apiResponse.data else {
            let message = apiResponse.error ?? "Unknown error"
            throw APIError.httpError(statusCode: httpResponse.statusCode, message: message)
        }

        return result
    }

    /// Выполняет запрос без ожидания данных в ответе (только `{ success, message }`).
    func requestVoid(_ endpoint: APIEndpoint) async throws {
        var urlRequest = try endpoint.urlRequest(baseURL: APIConfig.baseURL, encoder: encoder)

        if let token = KeychainService.shared.accessToken {
            urlRequest.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }

        let data: Data
        let response: URLResponse

        do {
            (data, response) = try await session.data(for: urlRequest)
        } catch let error as URLError {
            throw APIError.network(error)
        } catch {
            throw APIError.unknown(error)
        }

        guard let httpResponse = response as? HTTPURLResponse else {
            throw APIError.unknown(URLError(.badServerResponse))
        }

        if httpResponse.statusCode == 401 {
            throw APIError.unauthorized
        }

        // Декодируем envelope без generic data
        struct VoidResponse: Decodable {
            let success: Bool
            let error: String?
        }

        let apiResponse: VoidResponse
        do {
            apiResponse = try decoder.decode(VoidResponse.self, from: data)
        } catch {
            throw APIError.decoding(error)
        }

        guard apiResponse.success else {
            let message = apiResponse.error ?? "Unknown error"
            throw APIError.httpError(statusCode: httpResponse.statusCode, message: message)
        }
    }
}
