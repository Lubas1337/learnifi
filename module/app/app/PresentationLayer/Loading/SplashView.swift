//
//  SplashView.swift
//  app
//

import SwiftUI

struct SplashView: View {

    @State private var showLogo = false

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()

            HStack(spacing: 8) {
                Image(systemName: "antenna.radiowaves.left.and.right")
                    .foregroundStyle(Color.green)
                    .font(.system(size: 28, weight: .semibold))
                Text("Logo")
                    .font(.system(size: 24, weight: .semibold))
                    .foregroundStyle(Color.white)
            }
            .opacity(showLogo ? 1 : 0)
            .scaleEffect(showLogo ? 1.0 : 0.8)
        }
        .onAppear {
            withAnimation(.easeOut(duration: 0.6)) {
                showLogo = true
            }
        }
    }
}

#Preview {
    SplashView()
}
