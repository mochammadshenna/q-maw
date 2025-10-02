
package main

import (
    "net/http"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/firebase/genkit/go/genkit"
)

func runServer(g *genkit.Genkit) {
    r := gin.Default()

    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"ok": true})
    })

    r.POST("/api/s01/vanilla", func(c *gin.Context) {
        var in menuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS01Vanilla.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })
    r.POST("/api/s01/static", func(c *gin.Context) {
        var in menuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS01StaticMenu.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })

    r.POST("/api/s02/menuQuestion", func(c *gin.Context) {
        var in menuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS02MenuQuestion.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })

    r.POST("/api/s03/chat", func(c *gin.Context) {
        var in chatSessionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS03MultiTurnChat.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })

    r.POST("/api/s04/indexMenuItems", func(c *gin.Context) {
        var in []*menuItem
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS04IndexMenuItems.Run(c, in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })
    r.POST("/api/s04/ragMenuQuestion", func(c *gin.Context) {
        var in menuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS04RagMenuQuestion.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })

    r.POST("/api/s05/textMenuQuestion", func(c *gin.Context) {
        var in textMenuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS05TextMenuQuestion.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })
    r.POST("/api/s05/visionMenuQuestion", func(c *gin.Context) {
        var in menuQuestionInput
        if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
        out, err := FlowS05VisionMenuQuestion.Run(c, &in)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, out)
    })

    port := os.Getenv("PORT")
    if port == "" { port = "8080" }
    _ = r.Run(":" + port)
}
