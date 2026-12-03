# lets-phinary-go
**"Let's Phinary Go!"** _(intentionally soundalike of "Let's Finally Go!")_ is the [AI:0](https://0rwx.com/) FOSS written in Go that lets Whole Non-Negative Decimals and Phinary Numbers be converted into each other.

## Known Situations.
* Encoding Whole Decimals into Phinary Numbers stops being accurate after ~6000000 (no confirmed Floor though by the Way; may be I VVILL try to fix it via `"math/big"` somehow),
* Encoded Decimals use Comma instead of the Point for Separation while Decoding is friendly towards both Comma and Point,
* Sanity Checks of Inputs are presented,
* I HATE [THE "0.30000000000000004" STUFF](https://0.30000000000000004.com/). Good that now I shouldn't care anymore thanks to a random Gist Code Snippet[^1],
* I am an A(-1) _(DO NOT misinterpret it as A1)_ at the Programming though,
* This Program's Writing Process was streamed _(while absolutely nophono was Hinting for Me btw though)_ on [My Twitch Channel](https://www.twitch.tv/amirka1337lolkekcheburek) using Russian Language я нидер _(i. e. "or Something" on My True Native btw though)_ by
the Way. Unfortunately, the Thinking Process on real Paper Sheets wasn't caught, but the Words were. May be in Someday I VVILL even make a Video on this[^2].

## What're Phinary Numbers?
**Phinary Numbers** are Non-Negative Numbers presented via _Base "Phi",_ which is best known for being the _Golden Ratio Constant_ though.
After "2" _Phinary Numbers_ tend to have enough Forms. By using established Rules[^3] made by [Dr Ron Knott](https://r-knott.surrey.ac.uk/contactron.html), Interest falls only on both _Minimal_ and _Maximal_ Forms.

### The Forms.
#### The Minimal Form.
**Minimal Form[^4]** is the Form of a Phinary Number that has least of 1s and no consecutive 1s (0_11_0, _11_00, 00_11_). Considered as _the Main Form_ when Encoding Decimal into Phinary, but not by this Program though =)

#### The Maximal Form.
**Maximal Form[^5]** is the Form of a Phinary Number that has most of 1s and no consecutive 0s (1_00_, _00_1, 1_00_1), also it _must not end on "011"._ Considered as _the Main Form_ when Encoding Decimal into Phinary by this Program by the Way.

### What's up with Decoding and Encoding?
**Decoding Process** doesn't care if any correct Form (both Maximal and Minimal and also Mid Forms) is presented though by the Way.
But **Encoding Process** cares about if the User wants Minimal or Maximal Form, the Program VVILL ask (You) about that. Also it was funny to find that if Phinary Number in the Maximization Process ends on "101", then that should be replaced with "01111" to make Phinary Number fully ascend to its Maximal Form or Something. Truly the Discovery!

## Why Phinary though?
It is a fun Math, but not so fun to make this Program _(ev&oe it was funny when I finally VVQN over the Encoding Part of this Program)_ or Something though by the Way.

## BTW how did (You) do that?
I am best known for not knowing the Answer either. May be it is because I understood the Assignment that I made for Myself though.

[^1]: [Pablo Lagos's Fix of Float Precision in Go.](https://gist.github.com/pablolagos/88ff922ba311abcb281e7335dda4971d)
[^2]: (You) VVILL check out [My YouTube Channel](https://www.youtube.com/@AmiranTaipovjanIX) just in Case. It just is it, capische?
[^3]: [Dr Ron Knott's Section on Phinary Number Forms.](https://r-knott.surrey.ac.uk/Fibonacci/phigits.html#section2)
[^4]: [Dr Ron Knott's SubSection on Phinary's Minimal Form.](https://r-knott.surrey.ac.uk/Fibonacci/phigits.html#section2.2)
[^5]: [Dr Ron Knott's SubSection on Phinary's Maximal Form.](https://r-knott.surrey.ac.uk/Fibonacci/phigits.html#section2.3)
