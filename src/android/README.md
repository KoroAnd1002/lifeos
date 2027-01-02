# LIFEOS Android — by Koroand

Native Android shell (Java, no third-party dependencies) around the
exact same LIFEOS codebase as the laptop app, so every feature matches:
Today, Companion, Tasks, Calendar, Routines, Habits, Focus, Study,
Brain Dump, Journal, Lists, Goals, Progress, Device Centre, Help,
Settings, global search, reminders, print/export.

## Architecture
- `MainActivity` — WebView host with hardware acceleration, DOM
  storage, camera/microphone permission bridging, file chooser for
  backup import, progress bar, back navigation, lifecycle handling.
- Auto-discovery scans local subnets (Wi-Fi, laptop hotspot, USB-C
  tether) for the laptop hub (`/api/health`) — no typing needed.
- Connected mode loads the live app from the laptop; changes sync in
  real time both ways (Server-Sent Events + version-checked saves).
- Offline mode runs the bundled `assets/index.html` copy; changes
  queue and reconcile on reconnect.
- Pairing: 6-digit code from the laptop, token stored on the phone.
- No internet, no cloud, no account, no analytics, no background
  polling. Idle cost is effectively zero.

## Lightweight optimisation
- Single activity, no heavy libraries — light on RAM and battery;
  responsive layout; hardware-accelerated rendering follows the
  display refresh rate;
  gesture navigation and keyboard resize handled by the platform.

## Build (manual, no Gradle)
JDK 17 + Android build-tools 34:
aapt2 compile/link, javac --release 8, d8, zipalign, apksigner.
Signed with the Koroand keystore (CN=Koroand).

## Install
Copy LIFEOS.apk to the phone, tap it, allow "install unknown apps"
for your file manager/browser if Android asks. First launch:
Find my laptop automatically (same Wi-Fi / hotspot / USB-C tether),
or type the address from the laptop's Phone sync screen, then pair
with the 6-digit code.
