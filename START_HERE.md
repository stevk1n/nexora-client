# Founder setup
1. Extract the ZIP into a writable folder, keeping `.codex` and `AGENTS.md` intact.
2. On your development computer, open ChatGPT desktop, select Codex and open the extracted `nexora-client` folder as a local project. Alternatively use the Codex CLI in that folder. Use a current release supporting subagents.
3. Read [the Foundation report](docs/STATUS.md) before continuing an existing checkout. `CODEX_FIRST_PROMPT.md` records the original kickoff brief. The root agent is the project lead, and specialist profiles live under `.codex/agents/`.
4. Review the proposed desktop stack and first milestone plan in the report. Founder approval applies to external accounts and public distribution.
5. For future work, ask the lead to implement one approved milestone, delegate independent tasks and run QA/security review. Use separate Git worktrees for parallel code changes. The docs and decision log are the durable project memory.

If Codex does not load the custom agents, check that the hidden `.codex` directory survived extraction, that the folder is trusted, and that your client is current; use named role instructions manually if needed. Agent configs inherit your chosen model and permissions. Agents are invoked on demand, not continuously running. Optional scheduled reviews can be set up in Codex separately when the project is ready. Do not grant unrestricted permissions just to make a task run.

Official reference: https://learn.chatgpt.com/docs/agent-configuration/subagents
