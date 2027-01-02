# LIFEOS source code

The full source of LIFEOS by Koroand:

- `app/index.html` — the shared JavaScript app core (identical on phone and laptop)
- `laptop/` — Go laptop app + real-time sync hub (no internet, no cloud)
- `installer/` — Go Windows install wizard
- `content-pack/` — Go content library generator
- `android/` — native Java Android shell (widget, notifications, laptop discovery);
  copy `app/index.html` into `android/src/main/assets/` before building

Build notes: laptop/installer/content-pack are dependency-free Go
(`GOOS=windows go build`). Android builds with aapt2 + javac + d8 + apksigner,
minSdk 26, targetSdk 36, signed with your own key.

© Koroand. Source published for transparency and learning; all rights reserved
unless a licence file says otherwise.
