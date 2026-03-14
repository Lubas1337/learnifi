# Status Dashboard

**Plan**: auth-integration
**Updated**: 2026-03-13

## Progress

| # | Part | Status | Progress |
|---|------|--------|----------|
| 01 | Networking Layer | ✅ done | 100% |
| 02 | Keychain Storage | ✅ done | 100% |
| 03 | Auth Service | ✅ done | 100% |
| 04 | Login & Register UI | ✅ done | 100% |
| 05 | Password Reset | ✅ done | 100% |
| 06 | OAuth | ✅ done | 100% |
| 07 | Session Management | ✅ done | 100% |

## Overall: 7/7 parts complete

## Notes
- Все файлы созданы, UserSessionService удалён
- SourceKit диагностики — файлы нужно добавить в Xcode project
- OAuth Apple: бэкенд может потребовать endpoint `/auth/apple/callback` для приёма identity token (вместо code flow)
- Google OAuth callback scheme `app` нужно зарегистрировать в Info.plist
