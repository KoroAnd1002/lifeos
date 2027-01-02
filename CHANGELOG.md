# LIFEOS updates

## 2027-01-02 — A full day of LIFEOS: v1.3 → v1.5 🌿

One day, five releases, all shaped by real feedback:

- **v1.3** — Android home-screen Top 3 widget and native reminders that fire with the app closed.
- **v1.3.1** — Reliability: safe backup import with preview + Undo, messy-data recovery, storage-full warnings, first-run quick starts.
- **v1.3.2** — Android install fix (latest Android target, no more Play Protect block).
- **v1.3.3** — Bottom navigation sits above the phone's system bar, and finishing today's tasks earns fireworks 🎆.
- **v1.4** — "Still matters?" review moved up front with a count badge and a "Not today" snooze; capture-first first run; smarter Companion (drifting tasks, plan my week, evening wrap-up, low-energy days, English + Arabic); richer insights.
- **v1.5** — Clear a bad week's review in one tap ("Keep all" / "Park all in Someday", both with Undo, nothing deleted), widget review count, micro-interactions and habit celebrations.

Also today: the full source code is now published under `src/`, direct download links are at the top of the README, and LIFEOS has a contact address: koroand@muse.ai.

Thank you to everyone who commented, tested and pushed — several of today's changes exist because you asked. Keep it coming.

— Koroand 🌿

## 2027-01-02 — v1.5: clear it in under a minute 🍃✨

**🍃 "Still matters?" — one tap after a bad week**
- A follow-up from the same feedback that shaped v1.4: the review only works if it's clearable in under a minute after a bad week, or people avoid it and gentle rescheduling becomes hiding again. Fair point — fixed.
- New **"Keep all — ask again in 2 weeks"** and **"Park all in Someday"** buttons clear the whole list in a single tap, however long it is, with **Undo** if you tapped too fast. Nothing is ever deleted for you, and "Not today — ask me tomorrow" is still there.
- The home-screen widget now shows the 🍃 review count too, so nothing hides there either.

**✨ A little more delight**
- Buttons and checkboxes respond with a gentle press-and-pop; cards ease in; finishing a Top 3 task gets a small cheer, and habits celebrate 7, 30 and 100 days. All of it respects your animations setting and reduced-motion preferences — turn animations off and LIFEOS stays perfectly quiet.

Your existing data is untouched, and phone + laptop stay identical, synced with no internet, no cloud, no account.

— Koroand 🌿

## 2027-01-02 — v1.4: nothing quietly disappears 🍃

This round came straight from your feedback — thank you.

**🍃 "Still matters?" is now impossible to miss (and still guilt-free)**
- Tasks that keep getting reorganized used to sit in a quiet card at the bottom of Today. They now live **near the top**, with a 🍃 count badge on the Today menu item and a line in your morning briefing — so gentle rescheduling can never quietly hide something that matters.
- Same kind choices as before — **Keep**, **Someday**, or **Drop** — plus a new **"Not today — ask me tomorrow"** snooze for the whole card. Visible, never a guilt screen.

**👋 First minute, fixed**
- New installs now start with one thing: type it, tap **Add it for today**, done. It becomes your first Top 3 item. Mood check-ins and briefings wait until after you've captured something.

**🤖 A deeper Companion**
- Ask "show my drifting tasks", "plan my week", "evening wrap-up", or "low energy day" (Arabic works too).
- "What should I do next?" now reads your energy check-in: low energy gets the gentlest useful step, high energy gets the biggest thing.
- Sentence parsing understands "in 2 hours" and "بعد ساعتين".
- "What I'm noticing" insights now include your last 7 days, mood check-ins, drifting tasks, and your steadiest habit.

Your existing data is untouched, and phone + laptop stay identical, synced with no internet, no cloud, no account.

— Koroand 🌿

## 2027-01-02 — v1.3.3: bottom bar fix + fireworks 🎆

- 📱 The bottom navigation no longer hides under the phone's system bar — it sits safely above it, and the + button moved up too.
- 🎆 Finish everything scheduled for today and LIFEOS celebrates with fireworks on screen. (Turn animations off in Settings if you'd rather keep it quiet.)

— Koroand 🌿

## 2027-01-02 — v1.3.2: Android install fix

- 📱 The Android app now targets the latest Android version, so Google Play Protect no longer blocks installation with "Unsafe app blocked / built for an older version of Android."
- If you downloaded the APK earlier today and it refused to install, download it again — this build installs cleanly. Same signing key, your data is preserved on update.

— Koroand 🌿

## 2027-01-02 — v1.3.1: reliability round 🛟

A hardening pass, so LIFEOS looks after your data even when things go sideways.

**Safer backups**
- Importing a backup now shows what's inside it and asks first — no more accidental overwrites. And if you import the wrong file, **Undo import** brings your previous data straight back.
- Damaged, old, or partial backup files are repaired on the way in instead of breaking a screen: impossible dates, missing fields, and duplicate entries are tidied automatically.
- If your device storage fills up, LIFEOS now tells you instead of failing quietly.

**Steadier everywhere**
- Every screen was tested empty, with thousands of tasks, and with messy data — long lists stay capped so the app stays fast.
- If a screen ever hiccups, you get a recovery card pointing to your data, not a blank page.

**Easier first steps & accessibility**
- The welcome card now has one-tap quick starts: first task, small habit, or empty your head.
- Better screen-reader labels, a keyboard-reachable Import button, and a proper progress bar for Today.

Your existing data is untouched — this update only makes it harder to lose.

— Koroand 🌿

## 2027-01-02 — v1.3: widget, notifications, and an app that feels you

LIFEOS got more personal today — and more present on your phone.

**New**
- 🏠 **Home-screen widget** — your Top 3 (or today's first tasks) at a glance. It updates itself whenever you change anything in the app, and tapping it opens LIFEOS.
- 🔔 **Real notifications** — task and routine reminders now arrive as proper Android notifications even when LIFEOS is closed, and they survive a phone restart. Still gentle: one per task, never nagging.
- 💚 **Mood & energy check-in** — tell LIFEOS how you feel each day; it responds like a person, offers breathing when things are heavy, and can soften your day when energy is low.
- 🌅 **Morning briefing** — today's count, where to start, anything overdue, and your next big deadline, in one calm card.
- 🔍 **"What I'm noticing"** — on-device insights from your own patterns (your most-finished category, when you focus best, your average energy). Nothing leaves your device.
- 🌧️ **Ambient focus sounds** — rain, ocean, and brown noise, generated on-device. No downloads, works offline.
- ⚙️ **Much richer Settings** — accent colour, density, week start, animations, sounds, Companion tone (warm / direct / playful), and toggles for the check-in and briefing.
- 🤖 **A more empathetic Companion** — it understands "I'm tired", "I'm anxious", "I'm proud" (and Arabic too) and responds with care before productivity. It still only ever proposes; you approve.

**Also**
- The optional content library is now ~700 MB, so the full install lands in a friendlier size range while the app itself stays tiny and fast.
- Phone and laptop remain identical in features, synced in real time with no internet, no cloud, and no account.

— Koroand 🌿

## 2026-12-30 — "Still matters?" + installer fix

- 🍃 Tasks that keep getting reorganized (moved 3+ times, or overdue a week) now get a gentle review: **Keep**, **Someday**, or **Drop** — so the guilt doesn't just move somewhere less visible.
- 🔧 Fixed the installer failing to upgrade while LIFEOS was running in the background.
- 📱 Android app + private phone↔laptop sync (home Wi-Fi, laptop hotspot, or USB-C — no internet needed).

— Koroand 🌿
