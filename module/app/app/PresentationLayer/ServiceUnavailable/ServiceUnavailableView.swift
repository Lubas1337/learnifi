//
//  ServiceUnavailableView.swift
//  app
//

import SwiftUI

struct ServiceUnavailableView: View {
    let onRetry: () -> Void

    @State private var showIcon = false
    @State private var showText = false
    @State private var showButton = false
    @State private var isPulsing = false

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()

            VStack(spacing: 32) {
                Image(systemName: "wifi.slash")
                    .font(.system(size: 56, weight: .light))
                    .foregroundStyle(Color.white.opacity(0.7))
                    .scaleEffect(isPulsing ? 1.08 : 1.0)
                    .opacity(showIcon ? 1 : 0)
                    .offset(y: showIcon ? 0 : -10)

                VStack(spacing: 12) {
                    Text("Service Temporarily Unavailable")
                        .font(.system(size: 22, weight: .semibold))
                        .foregroundStyle(Color.white)
                        .multilineTextAlignment(.center)

                    Text("Please check your connection and try again")
                        .font(.system(size: 15))
                        .foregroundStyle(Color.white.opacity(0.6))
                        .multilineTextAlignment(.center)
                }
                .opacity(showText ? 1 : 0)
                .offset(y: showText ? 0 : 10)

                Button {
                    onRetry()
                } label: {
                    Text("Try Again")
                        .font(.system(size: 17, weight: .semibold))
                        .foregroundStyle(Color.white)
                        .frame(maxWidth: .infinity)
                        .frame(height: 56)
                        .background(.ultraThinMaterial)
                        .clipShape(.rect(cornerRadius: 30))
                }
                .padding(.horizontal, 24)
                .opacity(showButton ? 1 : 0)
                .offset(y: showButton ? 0 : 20)
            }
            .padding(.horizontal, 32)
        }
        .onAppear {
            withAnimation(.easeOut(duration: 0.7).delay(0.1)) {
                showIcon = true
            }
            withAnimation(.easeOut(duration: 1.0).repeat(while: true)) {
                isPulsing = true
            }
            withAnimation(.easeOut(duration: 0.7).delay(0.3)) {
                showText = true
            }
            withAnimation(.easeOut(duration: 0.7).delay(0.6)) {
                showButton = true
            }
        }
    }
}

private extension Animation {
    func `repeat`(while condition: Bool) -> Animation {
        repeatForever(autoreverses: true)
    }
}

#Preview {
    ServiceUnavailableView(onRetry: {})
}
