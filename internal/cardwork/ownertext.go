package cardwork

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/stevetosak/booster/internal/cards"
)

const mostText = 30_000

func (d *Deck) ownerText(c cards.Card) string {
	parts := []string{fmt.Sprintf(`This work is a card of booster's Board, %[1]s: booster card show %[1]s has it with the Operator's own words. You are the one owner of its Task. No other session chose or read it for you.`, c.ID)}
	if c.Title == "" {
		parts = append(parts, fmt.Sprintf(`The card has no title, so the Operator sees its work by an id alone. Before you change a file, say on the card what the work is, in one short line: booster card shape -title "<what it is>" %s`, c.ID))
	}
	parts = append(parts, fmt.Sprintf(`Look before you change a file which other work goes on in this repository: booster card list -project %[2]s -column work, and booster card show <its id> for its checkout and its branch. Where such work changes the same files, or yours needs its result, yours waits. Then:
1. Say it on the card: booster card wait -for <the other card> -reason "<why>" %[1]s. When booster answers that the other one waits for yours already, go on, since yours is first.
2. Leave your Task open and end your turn. booster wakes you with a prompt when the other card has its result or is closed, so keep no watch on it.
This holds until your Task is closed, also when you see it late in the work. booster card wait -for "" %[1]s takes it back.

Your close is the report that the Operator reads, and they start what comes next from there with one click. So the close names each next step that is no part of this Task, also one that the card's words only mention: %[3]s --next-card <its id>, once for each. A next step that has no card becomes a Note first, with a goal, a Done when and a kind. Start none of them yourself.`, c.ID, quoted(c.Project), d.command("planner task close")))

	_, starts := d.Store.Board()
	over, waited := starts.Waits[c.ID]
	again, asked := d.endedWaitOf(c, starts)
	switch {
	case waited && over.Over && over.Task == "":
		parts = append(parts, fmt.Sprintf("The card waited for %s (%s), which has its result, is closed or was taken apart. See first what came of it: booster card show %s", over.For, over.Reason, quoted(over.For)))
	case asked && again != nil:
		parts = append(parts, fmt.Sprintf("The card waited for %s (%s). The Operator has it start now all the same.", again.For, again.Reason))
	}
	if c.IsPlan() {
		parts = append(parts, fmt.Sprintf("Its work is one Plan. Write the Plan first, in the Plan page of the repository: a part whose heading is the card's title, with %s as its steps, in the order in which they are to be done. Name the page on your Task: %s --plan <the page>. The card then shows how many steps are done.", planSteps(c), d.command("planner task update")))
	}
	if c.Joined != nil {
		parts = append(parts, d.cardText(c))
	}
	return clipped(strings.Join(parts, "\n\n"), c.ID)
}

func clipped(text, id string) string {
	units := utf16.Encode([]rune(text))
	if len(units) <= mostText {
		return text
	}
	return strings.ToValidUTF8(string(utf16.Decode(units[:mostText])), "") + fmt.Sprintf("\n\n… booster card show %s has the rest.", id)
}
