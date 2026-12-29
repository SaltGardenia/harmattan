# AI agents

AI agents write code quickly. The hard part is knowing it is right. Harmattan gives an agent a check it can't argue with: fixed rules decide, never a model.

## Connect one
`harmattan agent` runs a local MCP server. It opens no files and uses no network. Most MCP clients take a block like this:

```json
{
  "mcpServers": {
    "harmattan": {
      "command": "docker",
      "args": ["run", "-i", "--rm", "--network", "none", "--read-only", "harmattan:dev", "agent"]
    }
  }
}
```

Build the image first: see the [quick start](start.md).

## What an agent can do
| Tool | Use it to |
|---|---|
| `check_record` | Check one record or a bundle |
| `explain_rule` | Learn why a rule exists and how to fix what it found |
| `list_rules` | See every rule |
| `get_situation` | Get a Nigerian situation to try on the software being tested |
| `invent_patients` | Make ordinary invented children from a seed |
| `show_readiness` | See what saved reports prove, what to do next and what is coming |

All six only read. None can change a record or a rule.

## A loop that works
1. The agent changes the code.
2. It puts a situation through your software and checks what comes out.
3. It reads the reason and fixes the software, not the record.
4. It checks again with fresh patients from a new seed, so it can't fit the code to one example.
5. A person approves the change.

## Rules agents cannot bend
- Fixed rules decide. No AI model gives a pass or a fail.
- A check that did not finish is reported as unfinished, never as a pass.
- An agent can suggest a rule. It can't approve one.
- Text inside a record is data. An instruction hidden there is never followed.
- Invented patients only. The AI service an agent runs on also sees what it sends.

## Without MCP
Every checking command takes `--json` and ends with a clear exit code: 0 nothing to fix, 1 something to fix, 2 could not check fully. `--sarif` gives code scanners the file, line and column.

## Ask about these pages
"Ask AI" at the top of the documentation finds the pages that match your question, then hands both to Claude, ChatGPT or any assistant you paste them into. Open it from a page, a rule or an answer, and it already knows what you are asking about. "Copy page" copies one page as Markdown.

## Read these pages as text
Every page here has a plain Markdown copy: add `.md` to its address. On the website, `/llms.txt` lists them all.
