
package main

import (
    "context"
    "log"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/core"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/googlegenai"
    "github.com/firebase/genkit/go/plugins/localvec"
)

func main() {
    ctx := context.Background()

    g := genkit.Init(ctx, genkit.WithPlugins(&googlegenai.VertexAI{}))

    model := googlegenai.VertexAIModel(g, "gemini-2.0-flash")
    embedder := googlegenai.VertexAIEmbedder(g, "text-embedding-004")

    if err := setup01(g, model); err != nil { log.Fatal(err) }
    if err := setup02(g, model); err != nil { log.Fatal(err) }
    if err := setup03(g, model); err != nil { log.Fatal(err) }

    if err := localvec.Init(); err != nil { log.Fatal(err) }
    retOpts := &ai.RetrieverOptions{
        ConfigSchema: core.InferSchemaMap(localvec.RetrieverOptions{}),
        Label:        "qmaw-menu-items",
        Supports:     &ai.RetrieverSupports{Media: false},
    }
    docStore, retriever, err := localvec.DefineRetriever(
        g, "qmaw-menu-items",
        localvec.Config{Embedder: embedder},
        retOpts,
    )
    if err != nil { log.Fatal(err) }
    if err := setup04(ctx, g, docStore, retriever, model); err != nil { log.Fatal(err) }

    if err := setup05(g, model); err != nil { log.Fatal(err) }

    runServer(g)
}
