# Hexagonal Architecture Rules

A short rulebook for this repo. Examples use the discord-bot service.

## Layout

```
cmd/api/main.go        composition root: builds adapters, builds the core, wires them
internal/ports/        interfaces and plain types that describe the core's boundary
internal/application/  the core: use cases and business rules
internal/adapters/     translation to and from one outside technology each
```

## 1. The core owns the behavior

- Business rules and use-case flow live in `application`: what happens on login, which message the user gets, when to call RPC.
- Adapters contain no business decisions. If an adapter has an `if` that expresses a rule about the product, move it to the core.
- Test: if you replaced Discord with Slack, only the Discord adapter should need rewriting. The core stays unchanged.

## 2. Dependencies point inward

- `adapters` may import `ports` and plain types from the core.
- `application` and `ports` never import `adapters`.
- `application` and `ports` never import an SDK or driver (discordgo, `net/rpc`, `database/sql`, an HTTP framework).
- Only `main.go` knows the concrete adapter types (your own, like `*adapters.DiscordAdapter`). The core receives them as port interfaces.
- SDK types are a separate rule: they appear only inside the adapter that wraps that SDK, and nowhere else, including `main.go`.

## 3. Ports speak the core's language

- Port signatures use plain Go types and types defined in `ports`. They never use SDK types.
- Name ports after what the core needs or offers, not after the technology: `DiscordGateway` with `SendMessage`, not `DiscordClient` with `ChannelMessageSend`.
- Keep ports small. One purpose per interface.

## 4. Separate ports by direction

| | Inbound (driving) | Outbound (driven) |
|---|---|---|
| Who calls | the outside calls the core | the core calls the outside |
| Who implements | **the core** | **the adapter** |
| Example | `BotHandler` | `DiscordGateway`, `RPCBroker` |

- Define the interface in `ports`, whichever side implements it.
- An inbound adapter holds a reference to the inbound port and calls it.
- An outbound adapter implements the outbound port, and the core calls it through the interface.

## 5. Adapters: one per technology

- Group by technology, not by direction. One `DiscordAdapter` can serve both directions: it implements `DiscordGateway` and calls `BotHandler`.
- Split into separate types only when the technologies differ, when the file is too large, or when you need to swap one direction on its own.
- An adapter talks to the core only through ports. It never calls core methods that aren't on a port, and the core never sees the adapter type.
- An adapter's job is protocol: wire formats, SDK quirks, retries, mapping SDK errors to core errors.

## 6. Translate at the boundary

- The adapter converts SDK types to port types on the way in, and port types to SDK types on the way out.
- SDK objects the core needs to act on later (like an interaction to reply to) are hidden behind a small interface. In the discord-bot, that is `Responder`, bound by the adapter to the SDK object.
- Do not pass `any` or the raw SDK object through the core as an opaque handle.

## 7. Wire in one place

- `main.go` (the composition root) reads config, builds adapters, injects them into the core, and starts everything.
- Constructors take interfaces and return concrete types.
- Cyclic wiring (the core needs the gateway, the adapter needs the core) is solved by passing the inbound handler to the adapter at start time: `disc.Start(svc)`.
- No globals, and no `init()` doing work beyond loading env in `main`.

## 8. Config and constants

- Environment values are read in `main.go` and passed in. The core never calls `os.Getenv`.
- No hardcoded IDs, URLs or hostnames in the core or the adapters. Pass them in as config.

## 9. Testing

- Unit-test the core with fakes of the outbound ports. No network, no SDK.
- Adapters get thin tests of their own: given an SDK event, the right port call is made. Given a port call, the right SDK call is made.
- Add a compile-time check that each adapter satisfies its port: `var _ ports.DiscordGateway = (*DiscordAdapter)(nil)`.

## Review checklist

Run these before merging a change:

- [ ] `grep -rn "<sdk-name>" internal/ports internal/application cmd` returns nothing. Adapters pass only plain values (strings, config structs) from `main.go`, so `main.go` doesn't need the SDK.
- [ ] No `import ".../adapters"` in `ports` or `application`.
- [ ] Every user-facing message and every flow decision is in `application`.
- [ ] Every adapter has a compile-time interface assertion.
- [ ] `main.go` is the only place concrete adapters are created.
- [ ] The core has at least one unit test using only fakes.

## Smells

- A struct in `adapters` with a name like `CommandHandler` or `Service`. That's usually core logic in the wrong place.
- A port interface that mirrors an SDK one-to-one.
- A port with a method that takes `*sdk.Something`.
- The core calling `Initialize()` on an adapter to make it register itself.
- Dead packages left over from a previous design (for example `discord-bot/rpc/rpc.go`).
