# Boodskap SDK for Go

Send values to your Space. Go 1.22 or newer, the standard library alone, no dependencies.

```
go get github.com/boodskap/boodskap-go
```

```go
thing, _ := boodskap.Connect("YOUR_SPACE_ADDRESS", "YOUR_THING_TOKEN")
thing.Send(map[string]any{"temperature": 21.5})
thing.Flush()
```

Both values are on your Thing's page, under "Show the code". Every name you send becomes a Signal with its
own live block; there is nothing to set up first.

## What `Send` does for you

- **Keeps a queue.** `Send` returns at once. If the network is away, messages wait (1,000 by default) and
  go out in order when it is back. `Flush()` waits until everything queued is delivered, so call it before
  your program ends.
- **Tries again**, waiting a little longer each time, when the network or the server has a bad moment.
  Every message has a random key that stays the same over every try, so it is never counted twice.
- **Stops at a limit.** When your plan's limit is reached it does not keep trying, and says which limit:

```go
_, err := thing.SendNow(map[string]any{"temperature": 21.5}) // SendNow waits for the answer
var limit *boodskap.LimitError
if errors.As(err, &limit) {
	fmt.Println("Limit reached:", limit.Meter, limit.Used, "of", limit.Limit)
}
```

Any other refusal is a `*boodskap.ProblemError` with the API's `Status`, `Title` and `Detail`.
`thing.Send(...)` gives a `*Sent`: `Result()` waits for the answer, `Done()` is a channel for `select`.
`thing.Pending()` says how many wait, `thing.FlushWithin(10 * time.Second)` waits no longer than that, and
`thing.Close()` stops. Options go after the token: `boodskap.WithOnProblem(func(error))` is told about every
message that could not be delivered; `WithQueueSize`, `WithRetry`, `WithMaxRetry` and `WithTimeout` change
the numbers; `WithThing("pump")` sends as that Thing when the token is an API key.

## Doing what your Space asks

A button, switch or slider on a Board sends your Thing a command: a name, and sometimes a value.

```go
thing.OnCommand(func(command boodskap.Command) error {
	if command.Name == "pump" {
		return setPump(command.Value == true)
	}
	return nil
})
```

When your function returns `nil`, the Space is told it was done, and the Board says "Done". If it returns
an error, the Space is not told, and `WithOnProblem` hears why. A command sent while your Thing was away
arrives when it is back, for an hour. A plain press has no value: `command.Value` is `nil`. The library
holds a connection open in the background (a WebSocket, from the standard library alone), so a command
arrives the moment it is sent. While that connection is away it asks every two seconds instead;
`thing.OnCommand(do, boodskap.Every(500*time.Millisecond))` asks more often, and `boodskap.WithoutHold()`
only asks. `OnCommand` returns a `*Listening`: its `Stop()` stops listening, and so does `thing.Close()`.
When `Stop()` returns, every command the library took has been run. It needs the Thing's own token.

## The whole API

The package `api` is a client for everything a person or an API key may do in a Space. It is written from
the API's OpenAPI document, one method for each route, named after the route.

```go
client, _ := api.New("YOUR_API_ADDRESS", "YOUR_API_KEY") // the Space address without /v1/spaces/<space>
made, err := client.PostV1SpacesKeyThings(ctx, "YOUR_SPACE_KEY", map[string]any{"name": "pump"})
thing, err := client.GetV1SpacesKeyThingsThing(ctx, "YOUR_SPACE_KEY", "pump")
```

An answer is the JSON as Go values (`map[string]any`, `[]any`, ...); `api.As[YourType](client.Get...(...))`
reads it into a type of your own. A refusal is a `*api.ProblemError` (`Status`, `Type`, `Title`, `Detail`,
`Meter`). What goes after the `?` is an `api.Query{"limit": "50"}`; `api.IdempotencyKey(key)`,
`api.IfMatch(etag)` and `api.ETag(&etag)` are options of a call.

## Working on it

The tests run against the API of this repository on a real port (`pnpm data:up`, and
`pnpm --filter @boodskap/simulator... build` first):

```
go test ./...
```

`api/client_gen.go` is written by `node sdks/tools/generate-go.mjs`; a test fails when it is out of date.

Apache-2.0.
