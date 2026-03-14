//
//  ExploreTabView.swift
//  app
//

import SwiftUI

struct ExploreTabView: View {

    var body: some View {
        NavigationStack {
            VStack(spacing: 24) {
                Spacer()

                Image(systemName: "safari")
                    .font(.system(size: 56, weight: .light))
                    .foregroundStyle(.tertiary)

                Text("Discover content and ideas")
                    .font(.system(size: 16))
                    .foregroundStyle(.secondary)

                Spacer()
            }
            .frame(maxWidth: .infinity)
            .navigationTitle("Explore")
        }
    }
}

#Preview {
    ExploreTabView()
}
