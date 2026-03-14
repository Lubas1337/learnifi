//
//  CreateTabView.swift
//  app
//

import SwiftUI

struct CreateTabView: View {

    var body: some View {
        NavigationStack {
            VStack(spacing: 24) {
                Spacer()

                Image(systemName: "plus.circle")
                    .font(.system(size: 56, weight: .light))
                    .foregroundStyle(.tertiary)

                Text("Start something new")
                    .font(.system(size: 16))
                    .foregroundStyle(.secondary)

                Spacer()
            }
            .frame(maxWidth: .infinity)
            .navigationTitle("Create")
        }
    }
}

#Preview {
    CreateTabView()
}
