# Rules sources

Where our rules text (R-04) comes from, and how the sources differ.
Raw copies are copyrighted; they stay in the tools repo cache.

## Where the raw copies live

1. Downloaded by `FourSoulsRepo/tools` (`scraper rules`).
2. Stored in its git-ignored `.cache/research/<source>/`.
3. Each file starts with its source URL and download date.
4. Nothing from them is copied here word for word.

## Sources

| ID | Source | Pages | Trust |
|----|--------|-------|-------|
| S-OFF | foursouls.com/rules | Overview, Quickstart, Extended Rulebook | Highest |
| S-RU | foursouls.ru/rules | Russian mirror of the same three pages | High; see differences |
| S-RED | r/FourSouls | Rules questions; Yuggy answers rank high | Medium |
| S-X | Tweets by Edmund McMillen, Yuggy, Kizzycocoa | Rulings | High for Ed and Yuggy |
| S-YUG | Yuggy's Reddit comments and tweets | Rulings with context | High |
| S-DIS | Discord "Турнирный сервер" | 100k messages of the rules channel | Medium |
| S-MAE | maestromedia.com challenge PDFs | Solo/co-op and challenge rules; How the Krampus Stole Christmas | Official; below S-OFF |
| S-DCR | Discord "Турнирный сервер", #правки-дополнения | 258 ruling notes with 190 screenshots | High; mostly Yuggy |

Order of trust when sources disagree:

1. Official Extended Rulebook and its Errata.
2. Edmund McMillen and Yuggy (Rules Tzar) rulings.
3. Russian translation.
4. Reddit and Discord discussions.
5. Anything unresolved becomes an open case for the owner (R-03).

## Official site (S-OFF)

1. Downloaded 2026-10-09.
2. Overview: about 200 words.
3. Quickstart Guide: about 3,000 words.
4. Extended Rulebook: about 18,500 words in 135 sections.
5. Main sections:
   1. Setup, Card Types, Game Zones, Abilities, Effects.
   2. Specific Mechanics (largest: 4,700 words, A–Z keywords).
   3. Turn Structure, Attacking, Purchasing, Refilling Slots.
   4. Death, Bartering, Dice Rolls, Priority, The Stack, Winning.
   5. Solitaire/Co-op, Challenges, Deck Ratios, Variants.
   6. Errata, Key Terms, FAQ, Credits.
6. The FAQ page holds only a question form.
7. Card pages carry no FAQs for the Base Game V2 cards.

## Reddit (S-RED)

1. Downloaded 2026-10-09 with a logged-in session (public JSON is blocked).
2. Flair "Gameplay Question"; Reddit search returns the newest 249.
3. Covers 2025-09-13 to 2026-10-09.
4. Answers come from regular community members; none by Yuggy.
5. Trust: medium; use as hints and for open cases, not as rulings.

## Yuggy, Rules Tzar (S-YUG)

1. Downloaded 2026-10-09 with logged-in sessions.
2. Reddit: 961 r/FourSouls comments, each with the message it answers.
   1. Period: 2019-03 to 2026-09.
3. X @YuggyHD: 841 tweets and 659 context tweets.
   1. Period: 2023-03 to 2026-08.
4. Mixed content: rulings, shop news, chat. Rulings rank high.
5. Searched for every Base Game card on 2026-10-12 (8.7): 294 questions.
   1. Rulings and tests: rules/open-questions.md, section S-YUG.

## Discord (S-DIS)

1. Downloaded 2026-10-09 in the logged-in Discord web app, read-only.
2. "Турнирный сервер", channel 799658243172335626 (rules discussion).
3. 100,050 messages from 2023-01-28 to 2026-10-09; older history not read.
4. Russian; players discuss cases and quote rulings.
5. Trust: medium; often agrees with S-RU, which this community maintains.
6. Searched for every Base Game card on 2026-10-12 (8.7), by Russian name.
   1. Names: foursouls.ru database migrations from the owner (not in the repo).
   2. Read: the 87 questions to the judges that name a Base Game card.
   3. Rulings: rules/open-questions.md, section S-DIS.

## X (S-X)

1. Downloaded 2026-10-09 with a logged-in session; pages rendered in Chrome.
2. The 9 tweets of R-07, each with its thread; the ruling is marked.
3. They date from 2018–2019, before the second edition.
4. Re-checked against current rules in open-questions.md.

## Russian translation (S-RU)

1. Downloaded 2026-10-09.
2. Same three pages; 136 sections against 135.
3. Most sections are full translations.
   1. Russian runs about 75% of the English word count.
4. Structure differences:
   1. Anatomy of a Card has four extra parts in Russian.
      1. Challenge difficulty symbol, original card name.
      2. Artist, card number.
   2. Only in English: "Additional Names".
   3. Only in English: counter subsections ({HP}, {ATK}, Eternal).
   4. Abilities: Russian lists Loot Abilities before Activated.
5. Content differences:
   1. Attacking: Russian splits rules into bullets with card examples.
      1. Examples: Bob's Brain, Pride, Mom's Shadows, Ambush!.
      2. The rules themselves match the English text.
   2. FAQ: English only points to the website.
      1. Russian holds card rulings (Two of Clubs, Ambush!, Keeper's Sack).
      2. Also: multi-dice choices, Isaac's Tears with coin flips.
      3. These are useful extra rulings; check each against English.
   3. Solitaire/Co-op: English starts with an older duplicate summary.
      1. Russian drops it; the subsections match.
      2. One rule differs: the timer drops on a death.
      3. English: only a death "during their turn"; Russian: any death.
      4. Listed as an open case (3.8).
   4. Errata: identical (left in English).

## Maestro Media challenges (S-MAE)

1. Cached 2026-11-10 in the tools repo, `.cache/research/maestro/`.
2. Files:
   1. `solo-coop-and-challenge-rules.pdf` and `.txt`: co-op and general challenge rules.
   2. `how-the-krampus-stole-christmas.pdf` and `.txt`: the Krampus challenge.
   3. `pilfering-krampus-cards.png`: the 4 boss cards, printed upside down.
3. The `.txt` files come from PDF extraction; some lines appear twice.
4. Trust: official (the publisher); S-OFF wins where they differ (Q-37, Q-38).
5. Used by rules/challenges.md (topics COOP, CHAL, KRAMPUS).
6. Trick or Treat, cached 2026-11-11 (14.29):
   1. `trick-or-treat.pdf` and `.txt`: the challenge, its competitive variant and FAQ.
   2. `trick-or-treat-cards-boss.png`: the 4 Mischievous The Haunt cards (PDF page 4), upside down.
   3. `trick-or-treat-cards-challenge.png`: the Trick/Treat cards (PDF page 5), upside down.
   4. Used by rules/challenges.md, topic TRICK.

## Discord corrections (S-DCR)

1. Downloaded 2026-12-15 in the logged-in Discord web app, read-only (3.9).
2. "Турнирный сервер", channel 839098621928407040 ("#правки-дополнения").
3. 258 messages from 2021-05-06 to 2026-12-15: the whole channel.
4. Each message: a Russian summary of a ruling by the server's judges.
5. Most attach screenshots of the English Discord's rules questions.
   1. 190 screenshots; Yuggy appears in 140 of them, Sevenut in 37.
   2. Their text is read by OCR (macOS Vision) into the digest.
   3. A sample checked by hand: text and card names come out right.
   4. Overlays in a screenshot (pop-ups) add noise lines.
6. Trust: high where Yuggy answers; else as S-DIS.
7. Digest: `.cache/research/discord/839098621928407040.md` in the tools repo.
