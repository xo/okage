# D113. The parts of an assembly stack from the bottom of their ink

Status: Decided, amends D78.

ivy found that the tall parentheses of a pmatrix of four rows were out of
place and clipped, in `latex2e/tex/testmath.tex` of its corpus. The cause
was in `assembleVertical` of `texmath`. It moved up by the full advance of
a part before it placed the part. So the whole assembly sat one bottom part
too high: 14.95 points at 10 points with Latin Modern Math. The top part
went over the height of the box, and the renderer of ivy clipped it. Each
delimiter that grows past its largest variant had this fault, such as a
tall bar, a tall double bar and a tall brace.

On 2026-12-12 the maintainers asked for the fix. The rule is this:

1. The parts go from the bottom to the top, as D78 already says.
2. The bottom of the ink of each part sits where the part below it ends,
   and the next part starts one full advance above it, less the overlap.
3. The parts of Latin Modern Math have their ink from 0 to their advance.
   The bar of STIX Two Math is its own part, with ink from −220 to 706
   units. So the bottom of the ink, and not the baseline, is what the rule
   places.
4. The box of the assembly follows the advances, as TeX does. `axisCentre`
   then puts the middle of the box on the math axis.

With Latin Modern Math at 10 points, the pmatrix of `testmath.tex` gets the
height 26.5 and the depth 21.5 points that pdfLaTeX gives. Its parentheses
are 43.25 points tall, which is 901/1000 of the 48 points, as TeX Appendix
G, rule 19, asks. The parentheses of cmex10 that pdfLaTeX builds are 44.9
points tall, because their parts have other sizes. Each parenthesis is 8.75
points wide in both.

`TestAssemblyInBox` in `texmath/assembly_test.go` makes sure that the ink
of each assembly is inside its box, that its middle is on the axis, and
that its parts touch. Thirteen snapshots of `texmath/testdata/snapshots`
changed. Only the places of the parts moved, and no box changed its size.
