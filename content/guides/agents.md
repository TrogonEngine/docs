# Review an agent’s changes

Preview a proposed edit in Waterworks or give an MCP client scoped access to a scene.

## Inspect a proposal {#work-with-an-agent}

1. [Open a room](https://trogonengine.github.io/docs/tutorials/waterworks/#open-editor) and select a test result. Choose **Copy brief** to inspect what would be sent.
2. Choose **Ask Codex** or **Ask Claude Code** to send the result to the CLI you signed in to. Requests can use your account’s quota.
3. To edit an entity, select it and choose **Propose**. Check the preview, then apply or discard it.

## Connect over MCP

An MCP client with edit permission can change a scene directly. A host built with `-tags agentapi` serves an API on a local socket, and `mcp-bridge` connects an MCP client to it. Tokens have scopes, such as reading or editing one scene. Use a read-only token for inspection. Normal builds do not contain the API.

See the [connection guide](https://github.com/TrogonEngine/trogon/blob/main/authoring/agents/GUIDE.md#connect-an-agent) and the [method reference](https://github.com/TrogonEngine/trogon/blob/main/authoring/agents/docs/agent-api.md).
