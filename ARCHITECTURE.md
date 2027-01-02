# LIFEOS — architecture & tech stack

LIFEOS is not an HTML app. The web pages in this repository are only the
landing page and privacy policy. The application itself is built from three
codebases that share one core:

| Layer | Language | Role |
|---|---|---|
| App core (identical on phone + laptop) | **JavaScript** (with HTML/CSS UI) | Tasks, daily reset, routines, habits, focus, journal, study, mood check-in, offline Companion (English + Arabic), insights |
| Laptop app, installer & sync hub | **Go** | Single Windows executable, install wizard, real-time phone↔laptop sync server (LAN / hotspot / USB-C, no internet) |
| Android app | **Java** (native shell) | Home-screen Top 3 widget, native notifications, auto-discovery of the laptop, camera/mic/voice bridging |

Design choices:
- **One shared JavaScript core** so phone and laptop features are identical and never drift apart.
- **Go for the laptop** so it ships as one dependency-free executable with a built-in sync hub.
- **Thin native Java shell on Android** for widgets, notifications and system integration at ~85 KB.
- **No cloud, no account, no tracking.** Data stays on your devices; sync is direct between phone and laptop.

Downloads: https://github.com/KoroAnd1002/lifeos/releases/tag/v1.0
Updates: [CHANGELOG.md](CHANGELOG.md)

— Koroand 🌿
