# discord-bot: Hexagonal Architecture Review

Each entry has the original problem, then the change that fixed it. Rule numbers refer to `hexagonal-architecture-rules.md`.

---

## 1. The Discord adapter depended on the core package

**You did:** `discord.DiscordConnection` imported `application` and held an `application.AuthManager`.

This breaks hexagonal architecture because dependencies must point inward (rule 2). An adapter should know only the `ports` package. Importing `application` ties the adapter to a concrete core package, and it means the interface the adapter calls belongs to the core, not to the boundary.

**The change:** the adapter now imports only `ports` and calls `ports.BotHandler`.

This fixes it because the adapter can be built and tested against any `BotHandler`, and the core can change internally without touching the adapter.

---

## 2. There was no inbound port

**You did:** defined `AuthManager` in `application/auth.go` and used it as the way Discord reached the core.

This breaks hexagonal architecture because an inbound port must be defined in `ports` (rule 4). A port that lives inside the core isn't a boundary. Its shape (`Login(username, id, token, nick) string`) also returned display text, so the core's contract was tied to a single kind of caller.

**The change:** added `ports.BotHandler` with `HandleCommand(CommandRequest)` and `OnReady()`. `BotService` implements it.

This fixes it because the boundary is now named in `ports`. The input is a plain `CommandRequest`, and the core decides what to do with it.

---

## 3. The core had no outbound port for Discord

**You did:** left the "I AM HERE" announcement inside the Discord adapter's `onReady`, and the core had no way to send a message.

This breaks hexagonal architecture because the core must reach outside systems through outbound ports (rules 3 and 4). A product behavior (announce on startup) was hidden in an adapter, and the core couldn't produce it or test it.

**The change:** added `ports.DiscordGateway` with `SendMessage` and `RegisterCommands`. `BotService.OnReady` calls `SendMessage` and owns the message text.

This fixes it because the core now drives the behavior and the adapter only performs the send. A test can check the announcement with a fake gateway.

---

## 4. Use-case flow lived in the adapter

**You did:** `command.go` switched on command names, deferred the reply, called `Auth.Login` or `Auth.Signup`, then edited the reply.

This breaks hexagonal architecture because adapters must hold no business decisions (rule 1). Which command maps to which use case, and the order "defer, work, reply", is behavior. The "replace Discord with Slack" test fails because a Slack adapter would have to reimplement it.

**The change:** `BotService.HandleCommand` now owns the command switch, the defer, RPC and edit sequence, and all user-facing messages. The adapter only turns an interaction into a `CommandRequest`.

This fixes it because a new chat platform needs a new adapter that translates events and nothing more. The flow stays in one place.

---

## 5. SDK types leaked out of the adapter

**You did:** exposed `Bot *discordgo.Session` as a public field. Public methods took or returned `*discordgo.Interaction`, `InteractionResponse`, `WebhookEdit` and `ApplicationCommand`. Package-level `LoginCommand` variables were discordgo structs.

This breaks hexagonal architecture because SDK types must stay inside the adapter that wraps the SDK (rules 2, 5 and 6). Anything that can reach these members can bypass the port and depend on discordgo.

**The change:** the session field is now unexported, and the adapter's public surface uses only port types. Command definitions are plain `ports.CommandDef` values in the core, and the adapter converts them to `discordgo.ApplicationCommand` when it registers them.

This fixes it because discordgo is now an implementation detail of one package. A discordgo upgrade or replacement affects only that package.

---

## 6. There was no `Responder` for interactions

**You did:** passed the raw `*discordgo.Interaction` around inside the adapter so it could reply later.

This breaks hexagonal architecture because an SDK object that the core needs to act on later must be hidden behind a small interface (rule 6).

**The change:** added `ports.Responder` with `Defer(ephemeral)` and `Edit(content)`. The adapter's unexported `interactionResponder` binds it to the interaction.

This fixes it because the core can reply to a user without knowing what an interaction is, and tests can use a recording fake.

---

## 7. The adapter relied on an SDK-specific user token

**You did:** passed `i.Member.User.Token` through the core into the RPC payload as `Token`.

This breaks hexagonal architecture because it carries an SDK field's meaning across the boundary (rule 6). It is also very likely empty for ordinary users. auth-service copies it but never uses it.

**The change:** removed `Token` from `ports.LoginPayload` and `ports.SignupPayload`. `ports.User` has only `ID`, `Username` and `DisplayName`.

This fixes it because port types now hold only data the core uses.

---

## 8. The RPC adapter produced user-facing text

**You did:** returned `LoginResponse{Message: "unable to connect to auth"}` from the RPC adapter on errors.

This breaks hexagonal architecture because wording shown to users is a core decision (rule 1). An adapter's job is protocol and mapping errors. The core also ignored this message, so the text was dead code.

**The change:** the adapter returns an empty response and the error. `BotService` chooses the message.

This fixes it because all user-visible text is now in `application/bot.go`.

---

## 9. The composition root did more than wiring

**You did:** put work in `init()` that could `log.Panic`. You hardcoded `"rpc-broker:5001"` in `main`. You passed four loose strings to `NewDiscordConnection`. `createSession` called `log.Panic` inside the adapter.

This breaks hexagonal architecture because wiring belongs in one explicit place (rule 7), and config values must come from outside (rule 8). Panics in constructors and `init()` hide failures and skip normal error handling.

**The change:** moved env loading into `main()`, which now exits with `log.Fatalf` on failure. `config.Config` carries all values, including a new `RPCAddress` read from `RPC_ADDRESS` with the old address as default. `NewAdapter` returns `(*Adapter, error)`. `main.go` builds the adapters and the core, then calls `disc.Start(svc)`.

This fixes it because errors are returned and handled in one place. Config is explicit, and the cyclic dependency (the core needs the gateway, the adapter needs the core) is resolved by passing the handler at start time.

---

## 10. There were no compile-time interface checks and no tests

**You did:** left adapters with no assertion that they satisfy their ports, and wrote no tests.

This breaks the testing rule (rule 9) and the review checklist. A drifting adapter would only fail where it was wired, and nothing proved the core worked without Discord or RPC.

**The change:** added `var _ ports.X = (*T)(nil)` for `Adapter`, `RPCBroker`, `interactionResponder` and `BotService`. Added `application/bot_test.go`, which tests the core with fakes only. It covers login success, unknown user, "already exists", RPC errors and the ready announcement.

This fixes it because interface drift is a build error, and the core's behavior is checked with no network and no SDK.

---

## 11. Dead and unused code

**You did:** defined `LoginDeferredCommand` ("login-slowly") but never registered or handled it. You also kept a duplicate `BotIdentity` struct in the adapter.

This breaks the hygiene the rules ask for ("dead code left from a previous design"). It adds surface that readers must understand but that does nothing.

**The change:** removed both. Command definitions now live in `application.Commands`.

This fixes it because every command defined is a command that's registered and handled.

---

## Result against the review checklist

| Check | Before | After |
|---|---|---|
| No SDK name in `ports`, `application`, `cmd` | pass for ports/application/cmd, but adapter exposed SDK types | pass, and adapter exposes none |
| `ports`/`application` never import `adapters` | pass | pass |
| All messages and flow decisions in `application` | fail | pass |
| Every adapter has a compile-time assertion | fail | pass |
| `main.go` is the only place adapters are created | pass | pass |
| Core has a unit test using only fakes | fail | pass |

Points still open:

- `rpc-contracts` and auth-service still carry the unused `Token` field. Removing it needs a change in `lib/` and `auth-service`.
- `ports.LoginResponse` and `SignupResponse` still have unused fields (`Message`, `ProfileExists`, `ProfileCreated`). They mirror the wire format and could be trimmed.
- The adapters have no tests of their own (rule 9). The Discord adapter would need a fake session, which discordgo doesn't make easy.
