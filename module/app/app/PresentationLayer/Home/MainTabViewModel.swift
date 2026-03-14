//
//  MainTabViewModel.swift
//  app
//

import SwiftUI

enum AppTab: Int, CaseIterable {
    case home
    case explore
    case create
    case profile

    var title: String {
        switch self {
        case .home: return "Home"
        case .explore: return "Explore"
        case .create: return "Create"
        case .profile: return "Profile"
        }
    }

    var systemImage: String {
        switch self {
        case .home: return "house"
        case .explore: return "safari"
        case .create: return "plus.circle"
        case .profile: return "person"
        }
    }
}

@MainActor
@Observable
final class MainTabViewModel {
    var selectedTab: AppTab = .home

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

}
