//
//  appApp.swift
//  app
//
//  Created by Abylay on 11.03.2026.
//

import SwiftUI

@main
struct appApp: App {
    @State private var coordinator = AppCoordinator()

    var body: some Scene {
        WindowGroup {
            AppRootView(coordinator: coordinator)
                .preferredColorScheme(.dark)
        }
    }
}
