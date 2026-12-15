// Package agent is contains the one ReAct loop; the model decides everything else,
// including what stays in its context.
//
// A run lives in a session directory. Only transcript edits are adopted at run time:
//
//	prompt.md         system prompt; loaded once at startup
//	config.json       runtime settings; loaded once at startup (each key documented in the file)
//	task.md           the task statement (first user message)
//	transcript.json   the input items sent to the model, rewritten after every turn; an edited file replaces the
//	                  in-memory transcript before the next call (reverted, with the error shown, if the API rejects it)
//	log/              journal.jsonl (every call/tool/note), harness.log, outputs/ (full tool outputs), result.md
//	.state/           meta.json (counters, hashes), transcript.last_good.json, last_error.txt
//
// The call trace (every request as sent, every outcome, every context edit) is kept outside this tree, in
// TraceDir(root), where the model does not look for the context it removed.
package agent
