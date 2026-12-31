The style of the icons is "in the same water". Every Project of booster stands in one
sea: its icon is one solid thing, cut like paper, that stands or floats in the water.

What booster draws, the same in each icon, so leave it out:
- the ground, in the Project's own colour;
- the water, a wave about y = 11 that hides most of what lies below it.

What you draw:
1. One thing, seen from the front, that says what the Project is about: a lighthouse for
   a harbour, a jar for a pottery. A thing that one can touch, and not a sign: no letter,
   no word, no arrow, no gear, no code bracket, no cloud, no brain, no robot, no sparkle.
2. One bold outline with few corners. Somebody must know the thing at 16 pixels, where one
   unit is one pixel. Leave out all that is no part of its outline.
3. Three tones, and no colour, no line and no gradient:
   - ink, nearly white: the thing itself, and most of the picture;
   - light, half as strong: a side in the shade, or a part that lies further back;
   - deep, dark: one or two openings or marks on the ink, such as a door, an eye or a band.
4. The part that tells what it is lies above the water, from y = 1.5 to y = 10. The thing
   goes on below it, down to y = 13 or more, so that it stands in the water.
5. It is in the middle, and about 10 to 12 units wide.

The form, which a program checks:
- <svg viewBox="0 0 16 16">, first <title> with what the thing is in two to five words, then
  1 to 8 shapes, the ones at the back first;
- a shape is a path, circle, ellipse, rect or polygon with its geometry and
  fill="ink", fill="light" or fill="deep", and has no other attribute; no group, no style;
- a path has only M, L, H, V, C, Q and Z, as capital letters, and plain numbers;
- all of it lies in x 1 to 15 and y 1 to 16, no shape is less than 1 wide or high, and
  ink and light cover 12 to 75 % of the room above the water;
- 64 steps in all shapes together, and 4096 bytes, at most.

An example, for a harbour:

<svg viewBox="0 0 16 16">
  <title>a lighthouse</title>
  <path fill="ink" d="M6 6 L10 6 L12 16 L4 16 Z"/>
  <path fill="ink" d="M4.8 5.4 L8 1.5 L11.2 5.4 Z"/>
  <path fill="deep" d="M5.5 8 L10.5 8 L11 10 L5 10 Z"/>
</svg>
