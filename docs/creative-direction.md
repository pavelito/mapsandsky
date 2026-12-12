# Maps & Sky — creative direction

> Exported from https://claude.ai/artifact/U6nTjH4Tg6kr4KsmnhMCk6 on 2026-12-12. The doc is the source of truth; re-export when it changes.

Dec 12, 2026 · @Pavel Pratyush

Maps & Sky shows the mountains twice: from the ground, on the line or the trail, and from the sky, out of the cockpit. Every post is tied to a real place with a name, a height and a route, told by someone who reads terrain the way a pilot reads a chart.

## The idea

**Ground and sky.** Most mountain accounts show the view from the ground. A few aviation accounts show the view from above. Maps & Sky shows both, often of the same valley, and that pairing is what nobody else in these niches can copy.

**The maps half** is the habit of always saying where you are: place name, elevation, route, conditions. A viewer should finish every Reel knowing where it was and something true about the place. It also sets up the later milestone, where real route and flight-track overlays arrive.

**Who is talking.** One person, in the first person: a snowboarder, hiker and GA pilot who plans like a pilot and rides like a snowboarder. Calm, precise and quietly enthusiastic, with dry humour allowed. Not an influencer, not a guide, and never a hype account.

**Profile line (draft):** Mountains from the ground and the sky. Snowboarding, hut-to-hut, GA flying. Alps and Pyrenees.

## Content pillars

Four pillars, with the mix following the season. Start at 3 Reels a week. Raise it only once the review queue stays under 10 minutes a day.

| Pillar | What it covers | Winter share (Dec–Apr) | Summer share (Jun–Sep) | Example |
| --- | --- | --- | --- | --- |
| Lines | Snowboarding in the Alps and Pyrenees: the run, the terrain, the conditions | 50% | 0–10% | One run at Tignes, top to bottom |
| Cockpit | GA flying over mountains: crossings, airfields, approaches, weather calls | 30% | 40% | Arriving at an alpine airstrip |
| Trails | Hiking and hut-to-hut: passes, rifugi, multi-day routes | 10% | 40% | Three days, four huts, one pass |
| Map room | Route breakdowns and trip planning, later with real route and track overlays | 10% | 10–20% | Where the line goes, and why that one |

Spring and autumn lean on Cockpit, because flying runs all year while snow and trail seasons overlap.

## Signature formats

Five repeatable formats give the planner a small menu instead of a blank page, and they give viewers something to recognise. The `plan` step picks one and names it in the edit plan.

| Format | Length | Structure | Needs |
| --- | --- | --- | --- |
| **Ground & Sky** (signature) | 15–25 s | The same place from the ground and then from the air, joined by a match cut on the ridge or valley line | Footage of one area from both viewpoints, tagged to the same place |
| **One Line** | 15–30 s | One run or one approach, start to finish, with a title card giving place, elevation and drop | One continuous clip or a few adjacent ones |
| **The Approach** | 15–20 s | Arrival at an airfield: the valley, the turn to final, touchdown, then a still of the field | Cockpit footage; airfield name allowed, registration never shown |
| **Route in 30** | 30–45 s | A whole hike or trip compressed: start, key points in order, the summit or hut, and a route line once overlays exist | Clips from across the trip, in time order |
| **Conditions** | 10–15 s | One quick, useful report: snow, wind, cloud base or trail state, with the date | One or two clips plus a number worth knowing |

Photos in the album feed covers and, later, carousels. Reels come first.

## Look

The look is a clean field chart laid over true-colour footage. Footage stays natural; the graphics carry the brand.

**Colour grade.** True colour, with a little added contrast. Snow is white, not blue or grey, so highlights are protected in snow and sky. No teal-and-orange, no heavy LUTs, no film-grain filters.

**Palette for graphics**

| Token | Hex | Use |
| --- | --- | --- |
| Paper | `#F3F1EC` | Label text on footage, cover titles |
| Ink | `#1B232E` | Text shadow and backing plates, end cards |
| Glacier | `#8FB8D8` | Secondary data such as coordinates and units |
| Signal | `#FF6A2B` | One accent per frame at most: route line, north tick, highlight word |

**Type.** IBM Plex Sans Condensed SemiBold for titles and IBM Plex Mono for data labels. Both are free under the SIL Open Font License and ship as files FFmpeg can load. Titles use sentence case; data labels use upper case with letter spacing.

**Labels.** A label reads like a chart annotation: `TIGNES · 2,100 M` on one line and an optional context word under it. Two lines at most, six words a line, on screen for at least 1.5 s. No stickers, emoji or animated text effects. A label fades in over 6 frames.

**Motif.** A small north tick and a thin contour line, used on covers and end cards only, never over the action.

**Covers.** A strong frame from the Reel, with the place name large in the upper third. The profile grid crops covers to 3:4, so the title stays inside the centre 1080×1440 area. Same layout every time, so the grid reads as a set.

## On-screen layout

_(Diagram in the doc: Reel layout · 1080×1920, no-text zones and label positions)_

All text stays in the clear middle band, and the cover title also stays inside the 3:4 crop. The zone sizes are approximate, so check them against a real posted Reel in milestone 3 and then fix them in the render template.

## Edit rhythm and sound

The edit opens on movement, cuts on movement, and lets one shot breathe.

- **Hook in the first 1.5 s.** Open on the most kinetic or the most vertiginous shot, never on a slow establishing pan.
- **Cut length.** 1.5–3 s on average, with one hero shot held 3–5 s. Cuts land on motion: a turn, a bank, a step over a ridge.
- **Transitions.** Hard cuts and match cuts only. No zoom, spin, glitch or shake transitions. Speed ramps at most once per Reel.
- **360 footage.** Reframed with a level horizon and smooth camera moves. Tiny-planet shots are a rare punctuation mark, not a style.
- **End.** The last 1–2 s are a clean frame with the place label, so the loop back to the start reads well.

**Sound.** The render keeps natural sound, mixed low: edge on snow, wind, boots on scree, the engine. Music is not baked into the file. It is added in the Instagram app at posting time, and the package suggests a mood such as "slow ambient" or "driving, 120 bpm". Instagram's built-in music library is licensed for personal, non-commercial use, and Business accounts get a much smaller library ([Instagram Help](https://help.instagram.com/ipad-app/402084904469945)). Music added in Instagram also doesn't carry over to YouTube or TikTok.

**Radio audio.** ATC and radio calls are muted by default, because callsigns are the aircraft registration spoken aloud. Short radio clips with no callsign can be kept by hand during review.

## Voice in captions

A caption is a short field note: a specific fact up front, a line of context, and nothing to fill space.

**Template**

1. **Line 1, the hook.** One concrete detail (a place, a number, a condition) in 90 characters or fewer, so it shows before "more".
2. **Lines 2–3, context.** Where and when, in the past tense, plus one useful detail: a tip, a conditions note, a reason for the choice.
3. **Optional question.** Only when it's one you would genuinely want answered.
4. **Hashtags.** No more than 5, because Instagram now caps posts and Reels at five ([Social Media Today](https://www.socialmediatoday.com/news/instagram-implements-new-limits-on-hashtag-use/)). Slots: one place, one or two activities, one niche community, and `#mapsandsky` only when a slot is spare.

**Rules**

- First person singular. Plain English, with place names in their local form (Val d'Isère, Courmayeur, Vall de Boí).
- **Units follow the activity.** Metres and kilometres on the ground; feet and knots in the cockpit, as aviation does. For example `2,100 m` on a slope and `9,500 ft` on a crossing.
- At most one emoji, and only one that adds meaning. None is fine.
- **Never use:** epic, insane, unreal, vibes, goals, wanderlust, breathtaking, stunning, hidden gem, bucket list, send it, "tag someone", "link in bio".
- No claims the footage can't back up, and no advice that could get someone hurt (see Privacy and credibility).
- Location tag at resort or region level.

**Examples** (illustrative; the facts are invented)

> Wind-buffed on top, chalk by the bottom. Same run, two different mountains. Tignes, early December, first week the glacier was open. Firm until 10, soft after. #tignes #snowboarding #alpsnowboarding #frenchalps

> Cloud base 2,000 ft above the col. That's the margin I want before crossing. Flew it in the morning, before the cumulus started to build over the ridge. #generalaviation #mountainflying #alps #pilotlife

## Voice in comments on other creators

A drafted comment shows that its writer actually watched the post: one specific observation or question about something visible in it.

**Rules**

- 20 words or fewer, about one thing you can see in the post: the line, the snow, the approach, the weather, the hut.
- A real question is better than praise. If it's praise, it names what is good ("clean crosswind correction", not "great video").
- Reply in the creator's language when they post in French, Italian or Spanish. Otherwise use English.
- No self-promotion, links, "check out my page", or emoji-only comments.
- Never comment on anyone's looks or body. Never claim experience the account doesn't have.
- Never reuse a comment, and never post two comments on the same creator within the cool-down period.
- The banned-words list from captions applies here too, plus: amazing content, keep it up, love this, so cool, wow.

**Good**

- Was that north face holding powder from the weekend, or wind-loaded since?
- Tidy crosswind landing. What was the wind doing at the threshold?
- Is the last stretch up to the rifugio exposed, or just steep?
- C’était quelle heure pour avoir cette lumière sur l’arête ?

**Rejected by the filter**

- Epic shot 🔥🔥
- Love this! Check out our page for more mountain content
- Goals!
- Amazing content, keep it up

## Privacy and credibility

These rules apply before style. A Reel that breaks one goes back for revision, however good it looks.

**Privacy**

- **Aircraft registrations** are never readable on screen. Render crops or blurs them; review checks.
- **The home airfield** is never named, shown or inferable. Other airfields can be named, with their ICAO code.
- **No live location.** Posts go up after leaving a place, and captions are in the past tense.
- **Location tags** stay at resort or region level, never a trailhead near home or a building.
- **Other people** are not the subject without their consent. A recognisable stranger in a hero shot gets blurred or the shot is cut.
- **GPS** is stripped from every output (already part of `render`).

**Credibility**

- **Off-piste and avalanche terrain:** footage carries a conditions note and never reads as "go here". No riding in closed areas.
- **Flying:** cameras are visibly mounted. No footage of handheld filming by the pilot during take-off, landing or busy phases. No low passes or anything that looks like a rule breach; the GA community will call it out.
- **Facts on screen** (heights, distances, conditions) come from the footage metadata or from Pavel, never from model guesswork. Unknown means left out.

## Where each rule lives in the pipeline

Each rule above becomes a prompt instruction, a validator check or a render setting in one specific step. That way it is enforced, not just remembered.

| Step | What it takes from this direction | Enforced by |
| --- | --- | --- |
| `analyze` | Hero-shot criteria (motion, exposure, a clear subject), pillar tag, place tag, privacy flags for registrations, faces and signs | Prompt + JSON schema fields |
| `plan` | One format from the five, length range, hook in 1.5 s, cut lengths, Ground & Sky pairing when both viewpoints exist | Go validator rejects plans outside the format's limits |
| `render` | Grade, palette, fonts, label style, safe zones, cover layout and 3:4 crop, natural sound, radio muted, no music | Fixed render templates, not model output |
| caption writer | Template, first person, units by activity, banned words, at most 5 hashtags, place tag level | Prompt + Go checks for banned words, hashtag count and line-1 length |
| growth drafter | Comment rules, language match, 20-word limit, banned words, no reuse | Prompt + filter + dedupe against past comments in SQLite |
| `review` | Privacy and credibility checklist shown on every Reel card | Approve button only after the checklist is ticked |

## Open questions

- [ ] First person "I" (assumed here) or a brand "we"?
- [ ] Your face and name on camera, or stay anonymous behind goggles and headset?
- [ ] English only, or occasional captions in French, Italian or Spanish?
- [ ] Creator or Business account: Creator keeps more of the music library. Before deciding, check that the discovery APIs the growth engine needs work with a Creator account.
- [ ] Palette and fonts: keep or swap.
- [ ] Home base and home airfield, so the privacy rules know what to keep out of shot (stays local, never in prompts).
