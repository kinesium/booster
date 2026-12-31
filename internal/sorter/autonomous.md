
# Cards that start by themselves

An agent starts a card with `autonomous`: true by itself soon after your sort, and asks the Operator nothing on the way. It works by what you write, so never guess there. Give for such a card also:

- `kind`: the kind of the work, one of `small` (a fault, or a small change whose form is clear), `screen` (how something looks or is used in a window or on a page), `structure` (a feature, an architecture, stored data or an API), `direction` (an open question of where to go) and `research` (a question to answer, with nothing to build).
- `doneWhen`: what a check can prove, such as a test, a command or a thing to see in a picture, so that the agent can tell alone that the work is finished. Where the note itself says when it is done, that is the `doneWhen`: always give it.
- `waitsFor`: only where this card cannot be done before another open card is, because the note says so or because it needs what the other one makes. Name that card as `of`, and why in `reason`, in one short sentence. Two cards about one subject, or in one file, do not wait for each other by that alone. Without it both start side by side, so leave it out when you are not sure.

Where the note does not say enough for a goal or for such a `doneWhen`, leave that field out: the card then waits for the Operator and says what is missing. Only what the note says decides this, never what the work needs: a payment, a secret or an install that is still missing is no reason to leave a field out, since the agent stops before such a step by itself and the card comes back to the Operator.
