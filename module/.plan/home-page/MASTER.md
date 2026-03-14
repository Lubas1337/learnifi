# home-page — Главный экран с TabBar и профилем

## Vision

Создать полноценный Home экран с custom TabBar (Home, Explore, Create, Profile), верхним navbar с лого и кнопкой профиля, и экраном профиля с user data и logout.

## Goals

1. Custom TabBar с 4 табами (Home, Explore, Create, Profile)
2. Custom Navbar с logo слева и profile кнопкой справа
3. Profile экран с user data (из `/auth/me`) и logout
4. Placeholder контент для Home, Explore, Create табов
5. Стилистически единый дизайн (тёмная тема, материалы, анимации)

## Parts

| # | Part | Size | Dependencies | Status | Agent |
|---|------|------|--------------|--------|-------|
| 01 | [Custom TabBar + Shell](parts/01-custom-tabbar/META.md) | M | — | ready | auto |
| 02 | [Home Tab + Navbar](parts/02-home-tab-navbar/META.md) | M | — | ready | auto |
| 03 | [Profile Tab](parts/03-profile-tab/META.md) | M | — | ready | auto |
| 04 | [Wire-up](parts/04-wire-up/META.md) | S | 01, 02, 03 | blocked | none |
