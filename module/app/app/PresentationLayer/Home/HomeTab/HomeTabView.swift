//
//  HomeTabView.swift
//  app
//

import SwiftUI

struct HomeTabView: View {

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 24) {
                    greetingSection
                    quickActions
                    recentSection
                }
                .padding(.horizontal, 20)
                .padding(.top, 24)
                .padding(.bottom, 40)
            }
            .navigationTitle("Home")
        }
    }

    // MARK: - Sections

    private var greetingSection: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Good morning")
                .font(.system(size: 28, weight: .bold))
            Text("What will you create today?")
                .font(.system(size: 16))
                .foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var quickActions: some View {
        HStack(spacing: 12) {
            quickActionCard(icon: "doc.text", title: "New Note", color: .blue)
            quickActionCard(icon: "checklist", title: "New Task", color: .green)
            quickActionCard(icon: "folder", title: "New Folder", color: .orange)
        }
    }

    private func quickActionCard(icon: String, title: String, color: Color) -> some View {
        Button {
            // TODO: action
        } label: {
            VStack(spacing: 10) {
                Image(systemName: icon)
                    .font(.system(size: 24))
                    .foregroundStyle(color)

                Text(title)
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity)
            .frame(height: 90)
        }
        .background(color.opacity(0.15))
        .clipShape(.rect(cornerRadius: 16))
    }

    private var recentSection: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text("Recent")
                .font(.system(size: 20, weight: .semibold))

            VStack(spacing: 1) {
                ForEach(0..<5) { index in
                    recentItem(title: "Document \(index + 1)", subtitle: "Edited recently", icon: "doc.text.fill")
                }
            }
            .background(Color.white.opacity(0.06))
            .clipShape(.rect(cornerRadius: 16))
        }
    }

    private func recentItem(title: String, subtitle: String, icon: String) -> some View {
        HStack(spacing: 14) {
            Image(systemName: icon)
                .font(.system(size: 18))
                .foregroundStyle(Color.blue)
                .frame(width: 36, height: 36)
                .background(Color.blue.opacity(0.15))
                .clipShape(.rect(cornerRadius: 8))

            VStack(alignment: .leading, spacing: 3) {
                Text(title)
                    .font(.system(size: 16, weight: .medium))
                Text(subtitle)
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
            }

            Spacer()

            Image(systemName: "chevron.right")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(.tertiary)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
    }
}

#Preview {
    HomeTabView()
}
