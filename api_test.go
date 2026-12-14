// SPDX-License-Identifier: Apache-2.0

package boodskap

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boodskap/boodskap-go/api"
)

// ---------- The client for the whole API, written from the OpenAPI document ----------

func TestTheAPIClientIsWrittenFromTheAPIAndAStaleOneFails(t *testing.T) {
	generator := filepath.Join(repoRoot(), "sdks", "tools", "generate-go.mjs")
	if out, err := exec.Command("node", generator, "--check").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// A document without one of the routes gives another text, so the check would fail.
	script := `import { readFileSync } from "node:fs"; import { targets } from ` + "\"file://" + filepath.ToSlash(generator) + "\"" + `;
const doc = JSON.parse(readFileSync(process.argv[1], "utf8"));
const [first] = targets(doc, process.argv[2]);
const again = targets(doc, process.argv[2])[0].text;
delete doc.paths["/v1/spaces/{key}/things/{thing}"];
console.log(first.file, first.text === again, first.text === readFileSync(first.file, "utf8"), targets(doc, process.argv[2])[0].text !== first.text);`
	out, err := exec.Command("node", "--input-type=module", "-e", script, filepath.Join(repoRoot(), "apps", "api", "dist", "openapi.json"), repoRoot()).CombinedOutput()
	here, _ := filepath.Abs(filepath.Join("api", "client_gen.go"))
	if err != nil || strings.TrimSpace(string(out)) != here+" true true true" {
		t.Fatalf("%v\n%s", err, out)
	}
	text := string(must(os.ReadFile(here)))
	if strings.Contains(text, "/internal/") || !strings.Contains(text, "DO NOT EDIT") {
		t.Fatal("the client holds what it should not, or does not say it is generated")
	}
}

func TestTheAPIClientMakesAThingReadsItBackAndGetsAProblem(t *testing.T) {
	ctx := context.Background()
	client := must(api.New(server.info.API, server.info.Reader))
	space := server.info.Address[strings.LastIndex(server.info.Address, "/")+1:]

	made, err := client.PostV1SpacesKeyThings(ctx, space, map[string]any{"name": "go-made", "label": "Made from Go"}, api.IdempotencyKey("go-made-once"))
	if err != nil {
		t.Fatal(err)
	}
	token, _ := made.(map[string]any)["token"].(string)
	if !strings.HasPrefix(token, "bst_") {
		t.Fatalf("made %v", made)
	}
	// The same key again is the first answer again, not a second Thing.
	again, err := client.PostV1SpacesKeyThings(ctx, space, map[string]any{"name": "go-made", "label": "Made from Go"}, api.IdempotencyKey("go-made-once"))
	if err != nil || again.(map[string]any)["token"] != token {
		t.Fatalf("again: %v %v", again, err)
	}

	type thing struct {
		Name  string   `json:"name"`
		Label *string  `json:"label"`
		Tags  []string `json:"tags"`
	}
	var etag string
	read, err := api.As[thing](client.GetV1SpacesKeyThingsThing(ctx, space, "go-made", api.ETag(&etag)))
	if err != nil || read.Name != "go-made" || read.Label == nil || *read.Label != "Made from Go" || etag == "" {
		t.Fatalf("read %+v (%q): %v", read, etag, err)
	}

	// The Thing sends with its token through the library, and the client reads the value back.
	sender := must(Connect(server.info.Address, token))
	if _, err := sender.SendNow(map[string]any{"go_level": 7}); err != nil {
		t.Fatal(err)
	}
	sender.Close()
	if !until(func() bool {
		page, err := client.GetV1SpacesKeyThingsThingSignalsSignalValues(ctx, space, "go-made", "go_level", api.Query{"limit": "10", "cursor": ""})
		if err != nil {
			return false
		}
		rows, _ := page.(map[string]any)["data"].([]any)
		return len(rows) == 1 && rows[0].(map[string]any)["value"] == 7.0
	}) {
		t.Fatal("the value did not come back")
	}

	// An update with the version that was read is taken; with an old one it is refused as a problem.
	if _, err := client.PatchV1SpacesKeyThingsThing(ctx, space, "go-made", map[string]any{"label": "Changed"}, api.IfMatch(etag)); err != nil {
		t.Fatal(err)
	}
	_, err = client.PatchV1SpacesKeyThingsThing(ctx, space, "go-made", map[string]any{"label": "Late"}, api.IfMatch(etag))
	var late *api.ProblemError
	if !errors.As(err, &late) || late.Status != 412 {
		t.Fatalf("an old version: %#v", err)
	}

	// A problem as its own type.
	_, err = client.GetV1SpacesKeyThingsThing(ctx, space, "go-never-made")
	var said *api.ProblemError
	if !errors.As(err, &said) || said.Status != 404 || said.Title == "" || said.Type == "" || err.Error() == "" {
		t.Fatalf("a Thing that is not there: %#v", err)
	}
	if _, err := api.As[thing](client.GetV1SpacesKeyThingsThing(ctx, space, "go-never-made")); !errors.As(err, &said) {
		t.Fatalf("As: %v", err)
	}
	stranger := must(api.New(server.info.API+"/", "bsk_not-a-key"))
	if _, err := stranger.GetV1SpacesKeyThings(ctx, space, nil); !errors.As(err, &said) || said.Status != 401 {
		t.Fatalf("a wrong key: %#v", err)
	}

	for _, address := range []string{"", "api.example", server.info.Address} {
		if _, err := api.New(address, "bsk_x"); err == nil {
			t.Fatalf("%q was taken for the API's address", address)
		}
	}
	if _, err := api.New(server.info.API, ""); err == nil {
		t.Fatal("no token was taken")
	}
}
