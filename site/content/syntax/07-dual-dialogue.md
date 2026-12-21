---
permalink: false
id: dual-dialogue
kicker: "6"
title: Dual Dialogue
order: 7
codeLang: downstage
codeLabel: downstage
code: |-
  HORATIO
  They're here.

  HAMLET ^
  Then let them come.
---
To mark simultaneous speech, add `^` to the end of the second character cue.
The first cue stays normal. For three or more voices at once, such as a round,
add `^` to every cue after the first; each part gets its own column.

The `^` must be the last character on the line, preceded by a space. Forced
character cues also work, as in
`@narrator ^`. If there is no previous dialogue block to pair with, the cue is
treated as normal dialogue.
