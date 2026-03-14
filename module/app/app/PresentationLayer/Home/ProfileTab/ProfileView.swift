//
//  ProfileView.swift
//  app
//

import SwiftUI

struct ProfileView: View {
    @State private var model: ProfileViewModel

    init(coordinator: AppCoordinator?) {
        let vm = ProfileViewModel()
        vm.coordinator = coordinator
        _model = State(wrappedValue: vm)
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 0) {
                    headerSection
                        .padding(.bottom, 32)

                    infoSection
                        .padding(.bottom, 24)

                    logoutButton
                        .padding(.horizontal, 20)
                }
                .padding(.top, 40)
                .padding(.bottom, 40)
            }
            .navigationTitle("Profile")
            .task {
                await model.loadProfile()
            }
        }
    }

    // MARK: - Header

    private var headerSection: some View {
        VStack(spacing: 16) {
            // Avatar with glass
            ZStack {
                Circle()
                    .fill(
                        LinearGradient(
                            colors: [.blue, .purple],
                            startPoint: .topLeading,
                            endPoint: .bottomTrailing
                        )
                    )
                    .frame(width: 88, height: 88)

                Text(model.initials)
                    .font(.system(size: 36, weight: .bold))
                    .foregroundStyle(Color.white)
            }
            .clipShape(Circle())

            // Email
            if let user = model.user {
                Text(user.email)
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundStyle(Color.white)

                HStack(spacing: 6) {
                    Image(systemName: user.emailVerified ? "checkmark.seal.fill" : "exclamationmark.triangle.fill")
                        .foregroundStyle(user.emailVerified ? Color.green : Color.orange)
                        .font(.system(size: 14))
                    Text(user.emailVerified ? "Verified" : "Not verified")
                        .font(.system(size: 14))
                        .foregroundStyle(Color.white.opacity(0.5))
                }
            } else if model.isLoading {
                ProgressView()
                    .tint(.white)
            }
        }
    }

    // MARK: - Info

    private var infoSection: some View {
        VStack(spacing: 1) {
            if let user = model.user {
                infoRow(icon: "person.fill", title: "Role", value: user.role.capitalized)
                infoRow(icon: "link", title: "Provider", value: user.provider.capitalized)
                infoRow(icon: "calendar", title: "Member since", value: model.memberSince)
            }
        }
        .background(Color.white.opacity(0.06))
        .clipShape(.rect(cornerRadius: 16))
        .padding(.horizontal, 20)
    }

    private func infoRow(icon: String, title: String, value: String) -> some View {
        HStack {
            HStack(spacing: 12) {
                Image(systemName: icon)
                    .font(.system(size: 16))
                    .foregroundStyle(Color.white.opacity(0.5))
                    .frame(width: 24)

                Text(title)
                    .font(.system(size: 16))
                    .foregroundStyle(Color.white.opacity(0.7))
            }

            Spacer()

            Text(value)
                .font(.system(size: 16, weight: .medium))
                .foregroundStyle(Color.white)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
    }

    // MARK: - Logout

    private var logoutButton: some View {
        Button {
            Task { await model.onLogoutTap() }
        } label: {
            HStack(spacing: 8) {
                Image(systemName: "rectangle.portrait.and.arrow.right")
                    .font(.system(size: 16))
                Text("Sign Out")
                    .font(.system(size: 17, weight: .semibold))
            }
            .foregroundStyle(Color.red)
            .frame(maxWidth: .infinity)
            .frame(height: 56)
        }
        .background(Color.red.opacity(0.1))
        .clipShape(.rect(cornerRadius: 16))
    }
}

#Preview {
    ZStack {
        Color.black.ignoresSafeArea()
        ProfileView(coordinator: AppCoordinator())
    }
}
