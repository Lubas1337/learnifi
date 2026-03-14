//
//  HealthCheckService.swift
//  app
//

import Foundation

final class HealthCheckService {

    private struct HealthData: Decodable {
        let status: String
    }

    func checkLiveness() async -> Bool {
        let url = APIConfig.baseURL.appendingPathComponent("health/live")
        var request = URLRequest(url: url)
        request.timeoutInterval = 5

        do {
            let (data, response) = try await URLSession.shared.data(for: request)
            guard let httpResponse = response as? HTTPURLResponse,
                  httpResponse.statusCode == 200 else {
                return false
            }
            let apiResponse = try JSONDecoder().decode(APIResponse<HealthData>.self, from: data)
            return apiResponse.success && apiResponse.data?.status == "alive"
        } catch {
            return false
        }
    }
}
