# Maps & Sky: creative direction (project memory)

Source of truth: the "Creative direction" tab in the Maps & Sky doc. Draft dated 2026-12-12. Items marked OPEN are not decided yet.

## Idea
- Maps & Sky shows the mountains twice: from the ground (the snowboard line, the trail) and from the sky (the GA cockpit).
- Every post is tied to a real place: name, elevation, route, conditions. A viewer should always know where it was.
- Voice: one person in the first person (OPEN: "I" vs "we"). Calm, precise, quietly enthusiastic, dry humour allowed. Never hype.

## Pillars and cadence
- Lines (snowboarding, Alps and Pyrenees). Cockpit (GA mountain flying). Trails (hiking, hut-to-hut). Map room (route breakdowns, later overlays).
- Winter (Dec–Apr): Lines 50%, Cockpit 30%, Trails 10%, Map room 10%.
- Summer (Jun–Sep): Cockpit 40%, Trails 40%, Lines 0–10%, Map room 10–20%.
- Start at 3 Reels a week.

## Formats (plan must pick exactly one)
| Format | Length | Structure |
| --- | --- | --- |
| ground_and_sky | 15–25 s | Same place from the ground, then from the air, joined by a match cut |
| one_line | 15–30 s | One run or approach start to finish, title card with place, elevation, drop |
| approach | 15–20 s | Valley, turn to final, touchdown, still of the field. Never show the registration |
| route_in_30 | 30–45 s | Whole trip in time order: start, key points, summit or hut |
| conditions | 10–15 s | One useful report (snow, wind, cloud base, trail) with the date |

## Edit
- Hook in the first 1.5 s: open on the most kinetic or vertiginous shot, never a slow establishing pan.
- Average cut 1.5–3 s. One hero shot held 3–5 s. Cut on motion.
- Hard cuts and match cuts only. No zoom, spin, glitch or shake transitions. At most one speed ramp.
- 360: level horizon, smooth moves. Tiny-planet shots rare.
- End on a clean 1–2 s frame with the place label.

## Sound
- Keep natural sound, mixed low. Never bake music into the render.
- The package suggests a music mood. Music is added in the Instagram app at posting time (in-app library is personal-use; Business accounts get a smaller library).
- Mute ATC and radio audio by default: callsigns are registrations.

## Render
- Grade: true colour, slight contrast, snow stays white, protect highlights. No LUT looks, no teal-orange, no grain.
- Palette: Paper #F3F1EC (label text), Ink #1B232E (shadow, plates, end cards), Glacier #8FB8D8 (secondary data), Signal #FF6A2B (one accent per frame at most).
- Fonts (SIL OFL): IBM Plex Sans Condensed SemiBold for titles (sentence case); IBM Plex Mono for data labels (upper case, letter spaced).
- Label format: `PLACE · ELEVATION` plus an optional context word. Two lines max, six words per line, at least 1.5 s on screen, 6-frame fade in.
- Safe zones on 1080×1920 (approximate, verify in milestone 3): no text in the top ~250 px, bottom ~640 px or right ~120 px. Place label lower left in the clear band.
- Cover: strong frame, place name large in the upper third, inside the centre 1080×1440 (3:4 profile-grid crop). Same layout every time.
- Motif (north tick, thin contour line) on covers and end cards only.

## Captions
- Line 1: one concrete detail (place, number, condition), 90 characters or fewer.
- Lines 2–3: where and when in the past tense, plus one useful detail.
- Optional genuine question.
- At most 5 hashtags (platform cap): place, 1–2 activity, niche community, `#mapsandsky` only if a slot is spare.
- Units: metres/km on the ground; feet and knots in aviation content.
- At most one meaningful emoji. Local place names (Val d'Isère, Courmayeur).
- Location tag at resort or region level.
- Banned: epic, insane, unreal, vibes, goals, wanderlust, breathtaking, stunning, hidden gem, bucket list, send it, "tag someone", "link in bio".

## Comments on other creators (growth drafter)
- 20 words or fewer, about one specific visible thing (line, snow, approach, weather, hut).
- Prefer a real question. Praise must name what is good.
- Match the creator's language (FR, IT, ES); otherwise English.
- No self-promotion, links, "check out my page", emoji-only. Nothing about looks or bodies. No claimed experience.
- Never reuse a comment. Respect the per-creator cool-down.
- Extra banned phrases: amazing content, keep it up, love this, so cool, wow.
- Good: "Tidy crosswind landing. What was the wind doing at the threshold?"
- Rejected: "Epic shot 🔥🔥", "Love this! Check out our page".

## Privacy (hard rules, checked in review)
- No readable aircraft registrations. Crop or blur in render.
- Never name, show or make inferable the home airfield or home base (values stay local, never sent in prompts).
- No live location: post after leaving.
- Strangers are not the subject. Blur a recognisable stranger in a hero shot or cut the shot.
- Strip GPS from all outputs.

## Credibility (hard rules)
- Off-piste and avalanche terrain gets a conditions note and never reads as "go here". No closed areas.
- Flying: cameras visibly mounted. No handheld filming by the pilot in take-off, landing or busy phases. No low passes or anything that looks like a rule breach.
- On-screen facts come from metadata or from Pavel, never model guesses. Unknown means left out.

## Enforcement map
- analyze: hero-shot criteria, pillar and place tags, privacy flags (registrations, faces, signs) as schema fields.
- plan: format from the table, length limits, hook timing. Go validator rejects violations.
- render: fixed templates for grade, palette, fonts, labels, safe zones, cover; natural sound only; radio muted.
- caption: Go checks banned words, hashtag count ≤ 5, line-1 length ≤ 90.
- growth drafter: filter for banned words and length, dedupe against past comments in SQLite.
- review: privacy and credibility checklist must be ticked before Approve.

## OPEN
- "I" vs "we"; face and name on camera; English only or some FR/IT/ES; Creator vs Business account (check discovery APIs work with Creator); palette and fonts; home base and home airfield values.
