window.iconProjects = [
  { name: "harbor", is: "a harbour's berths and arrivals", letters: "ha", colour: 0 },
  { name: "ledger", is: "bookkeeping for a small shop", letters: "le", colour: 1 },
  { name: "atlas", is: "maps for walkers", letters: "at", colour: 2 },
  { name: "orchard", is: "what grows where, and when it is ripe", letters: "or", colour: 4 },
  { name: "kiln", is: "firing plans for a pottery", letters: "ki", colour: 7 },
  { name: "nightjar", is: "a log of sounds in the night", letters: "ni", colour: 9 },
];

const line = (d) => `<path d="${d}" fill="none" stroke="ink" stroke-width="1.5"/>`;
const solid = (d, tone) => `<path d="${d}" fill="${tone}"/>`;
const dot = (x, y, r, tone) => `<circle cx="${x}" cy="${y}" r="${r}" fill="${tone}"/>`;

window.iconStyles = {
  halves: {
    name: "A. Two halves",
    says: "Solid bodies, each cut down its middle: the left half in the light, the right half in the shade. One dark opening. No line.",
    drawn: {
      harbor: solid("M6 6 L8 6 L8 14 L4.5 14 Z", "ink") + solid("M8 6 L10 6 L11.5 14 L8 14 Z", "light") + solid("M5 5.5 L8 1.5 L8 5.5 Z", "ink") + solid("M8 1.5 L11 5.5 L8 5.5 Z", "light") + solid("M7 14 L7 11 L9 11 L9 14 Z", "deep"),
      ledger: solid("M1.5 3 L8 4.5 L8 14 L1.5 12.5 Z", "ink") + solid("M14.5 3 L8 4.5 L8 14 L14.5 12.5 Z", "light") + solid("M3 6.5 L6.5 7.3 L6.5 8.8 L3 8 Z", "deep"),
      atlas: solid("M8 1.5 A5 5 0 0 0 3 6.5 C3 10 8 14.5 8 14.5 Z", "ink") + solid("M8 1.5 A5 5 0 0 1 13 6.5 C13 10 8 14.5 8 14.5 Z", "light") + dot(8, 6.5, 2, "deep"),
      orchard: solid("M8 1.5 A4.8 4.8 0 0 0 8 11 Z", "ink") + solid("M8 1.5 A4.8 4.8 0 0 1 8 11 Z", "light") + solid("M7 10 L9 10 L9 14.5 L7 14.5 Z", "ink") + dot(10, 7, 1.3, "deep"),
      kiln: solid("M8 2 L5.5 2 L5.5 4.5 C2 7 2 11 5 14 L8 14 Z", "ink") + solid("M8 2 L10.5 2 L10.5 4.5 C14 7 14 11 11 14 L8 14 Z", "light") + solid("M3.5 8 L12.5 8 L12.7 9.7 L3.3 9.7 Z", "deep"),
      nightjar: solid("M1 8 C3 4 5 3 8 3 L8 13 C5 13 3 12 1 8 Z", "ink") + solid("M15 8 C13 4 11 3 8 3 L8 13 C11 13 13 12 15 8 Z", "light") + dot(8, 8, 2.3, "deep"),
    },
  },
  line: {
    name: "B. One line and a light",
    says: "A line of one width with round ends, and one dot, the light, where the thing does its work.",
    drawn: {
      harbor: line("M5 14 L6.3 6 L9.7 6 L11 14 M3 14 L13 14") + dot(8, 3.2, 1.6, "ink"),
      ledger: line("M8 4.5 C6 3 4 3 2 3.5 L2 12.5 C4 12 6 12 8 13.5 C10 12 12 12 14 12.5 L14 3.5 C12 3 10 3 8 4.5") + dot(8, 8.8, 1.4, "ink"),
      atlas: line("M8 14.5 C8 14.5 3 10 3 6.5 A5 5 0 0 1 13 6.5 C13 10 8 14.5 8 14.5") + dot(8, 6.5, 1.6, "ink"),
      orchard: line("M8 14.5 L8 9 M8 11 A4.5 4.5 0 1 1 12.4 7.3") + dot(11.6, 10.6, 1.6, "ink"),
      kiln: line("M5.5 2 L10.5 2 M6 2 L6 4.5 C2.5 7 2.5 11 5 14 L11 14 C13.5 11 13.5 7 10 4.5 L10 2") + dot(8, 9.5, 1.6, "ink"),
      nightjar: line("M1.5 8 C4 3.5 12 3.5 14.5 8 C12 12.5 4 12.5 1.5 8") + dot(8, 8, 1.8, "ink"),
    },
  },
  water: {
    name: "C. In the same water",
    says: "One solid thing in ink that stands or floats in water. booster draws the water, the same in each, over the lower part.",
    water: true,
    drawn: {
      harbor: solid("M6 6 L10 6 L12 16 L4 16 Z", "ink") + solid("M4.8 5.4 L8 1.5 L11.2 5.4 Z", "ink") + solid("M5.5 8 L10.5 8 L11 10 L5 10 Z", "deep"),
      ledger: solid("M1.5 3 L7.4 4.4 L7.4 16 L1.5 16 Z", "ink") + solid("M14.5 3 L8.6 4.4 L8.6 16 L14.5 16 Z", "light") + solid("M3 6.3 L6 7 L6 8.6 L3 7.9 Z", "deep"),
      atlas: solid("M8 1.5 C4.8 1.5 2.6 3.8 2.6 6.6 C2.6 10.5 8 16 8 16 C8 16 13.4 10.5 13.4 6.6 C13.4 3.8 11.2 1.5 8 1.5 Z", "ink") + dot(8, 6.5, 2.2, "deep"),
      orchard: solid("M7 9 L9 9 L9.4 16 L6.6 16 Z", "light") + dot(8, 6.2, 4.7, "ink") + dot(6.3, 7, 1.3, "deep") + dot(9.7, 5, 1.3, "deep"),
      kiln: solid("M5 1.6 L11 1.6 L10.5 4 C14.5 7 14.5 12 12 16 L4 16 C1.5 12 1.5 7 5.5 4 Z", "ink") + solid("M3 7.2 L13 7.2 L13.4 9.2 L2.6 9.2 Z", "deep"),
      nightjar: solid("M8 16 C3 15 1.5 10 2.5 2 C4.5 2.3 5.5 3 6.3 4 L9.7 4 C10.5 3 11.5 2.3 13.5 2 C14.5 10 13 15 8 16 Z", "ink") + dot(5.6, 7.2, 1.5, "deep") + dot(10.4, 7.2, 1.5, "deep"),
    },
  },
};
