//
//  MainTabView.swift
//  app
//

import SwiftUI

struct MainTabView: View {
    @State private var model: MainTabViewModel

    init(coordinator: AppCoordinator) {
        let vm = MainTabViewModel()
        vm.coordinator = coordinator
        _model = State(wrappedValue: vm)
    }

    var body: some View {
        TabView(selection: $model.selectedTab) {
            Tab(AppTab.home.title, systemImage: AppTab.home.systemImage, value: .home) {
                HomeTabView()
            }
            Tab(AppTab.explore.title, systemImage: AppTab.explore.systemImage, value: .explore) {
                ExploreTabView()
            }
            Tab(AppTab.create.title, systemImage: AppTab.create.systemImage, value: .create) {
                CreateTabView()
            }
            Tab(AppTab.profile.title, systemImage: AppTab.profile.systemImage, value: .profile) {
                ProfileView(coordinator: model.coordinator)
            }
        }
    }
}

#Preview {
    MainTabView(coordinator: AppCoordinator())
}
