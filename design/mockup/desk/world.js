/* The invented tabs of the mockup: talks with a folder of their own, and work in a folder that the Operator chose. */
window.deskWorld = {
  talks: [
    { id: "heat", name: "Heat pump for the house", state: "idle" },
    { id: "photos", name: "Photo backup, three ways", state: "waiting" },
    { id: "walk", name: "Four days of walking", state: "idle" },
    { id: "login", name: "The login form", state: "working", folder: "ferry-web" },
    { id: "prices", name: "Prices per berth", state: "idle", folder: "ferry-api" },
  ],
  said: {
    heat: [
      ["you", "Which heat pump fits an old house with radiators?"],
      ["tool", "Web Search", '"heat pump old house radiators flow temperature"', "Found 10 results"],
      ["say", "One question decides it: how warm the water in your radiators has to be on the coldest day."],
      ["item", "1. Up to 50 degrees: an air heat pump works, and your radiators can stay."],
      ["item", "2. From 50 to 60 degrees: change the two or three smallest radiators first."],
      ["item", "3. Above 60 degrees: insulate first, and look at the pump after that."],
      ["say", "You can find it out this winter. Set the boiler to 50 degrees on a cold day and see which rooms stay cold."],
      ["you", "Write that test down as a list that I can print."],
      ["tool", "Write", "radiator-test.md", "Wrote 24 lines"],
      ["say", "It is in radiator-test.md, one page, with a line for each room."],
    ],
    login: [
      ["you", "The login form keeps the old message after a second try. Show me the cause first, change nothing yet."],
      ["tool", "Read", "src/login/form.ts", "Read 88 lines"],
      ["say", "The message is cleared when the answer comes, and not when you send. So the old one stays while the second try runs."],
      ["say", "I would clear it in send(), in line 41. May I change that line?"],
      ["you", "Yes, only that line. Then run the tests of the form."],
      ["tool", "Edit", "src/login/form.ts", "Added 1 line"],
    ],
  },
  asks: "What can I delete in here?",
  folders: [["Its own", "for a talk, in ~/Conversations"], ["ferry-web", "~/work/ferry-web"], ["ferry-api", "~/work/ferry-api"], ["Downloads", "~/Downloads"], ["Another folder…", ""]],
};
