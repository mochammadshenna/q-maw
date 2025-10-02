
package main

type menuItem struct {
    Title       string  `json:"title"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
}

type menuQuestionInput struct {
    Question string `json:"question"`
}

type answerOutput struct {
    Answer string `json:"answer"`
}

type dataMenuQuestionInput struct {
    MenuData []*menuItem `json:"menuData"`
    Question string      `json:"question"`
}

type textMenuQuestionInput struct {
    MenuText string `json:"menuText"`
    Question string `json:"question"`
}
