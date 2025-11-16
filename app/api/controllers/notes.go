package controller

import (
	"net/http"
	"slavpanel/app/api/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (c Controller) Notes(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	sections, err := c.DB.GetSectionsByUserID(userID)
	if err != nil {
		logrus.Printf("Unable to fetch sections: %v", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"error": "Unable to fetch sections"})
		return
	}

	notes, err := c.DB.GetNotesByUserID(userID)
	if err != nil {
		logrus.Printf("Unable to fetch notes: %v", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"error": "Unable to fetch notes"})
		return
	}

	for i, section := range sections {
		for _, note := range notes {
			if note.SectionID == section.ID {
				sections[i].Notes = append(sections[i].Notes, note)
			}
		}
	}

	// Fetch todo lists and items
	todoLists, err := c.DB.GetTodoListsByUserID(userID)
	if err != nil {
		logrus.Printf("Unable to fetch todo lists: %v", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"error": "Unable to fetch todo lists"})
		return
	}

	todoItems, err := c.DB.GetTodoItemsByUserID(userID)
	if err != nil {
		logrus.Printf("Unable to fetch todo items: %v", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"error": "Unable to fetch todo items"})
		return
	}

	// Group todo items by list
	for i, todoList := range todoLists {
		for _, item := range todoItems {
			if item.TodoListID == todoList.ID {
				todoLists[i].Items = append(todoLists[i].Items, item)
			}
		}
	}

	noteIDParam := ctx.Param("id")
	var selectedNote models.Note
	if noteIDParam != "" {
		selectedNoteID, err := strconv.Atoi(noteIDParam)
		if err == nil {
			selectedNote, err = c.DB.GetNoteByID(selectedNoteID, userID)
			if err != nil {
				logrus.Printf("Unable to fetch selected note: %v", err)
			}
		}
	}

	data := gin.H{
		"Title":        "Notes",
		"IsLoggedIn":   ctx.GetBool("IsLoggedIn"),
		"IsAdmin":      ctx.GetBool("IsAdmin"),
		"Username":     ctx.GetString("Username"),
		"Sections":     sections,
		"TodoLists":    todoLists,
		"SelectedNote": selectedNote.ID != 0,
		"Note":         selectedNote,
	}

	ctx.HTML(http.StatusOK, "notes", data)
}

func (c *Controller) CreateNote(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	var req struct {
		SectionID int    `json:"section_id" binding:"required"`
		Header    string `json:"header" binding:"required"`
		Content   string `json:"content"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Printf("JSON bind error: %v", err)
		logrus.Printf("Raw request body would be here")
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please fill out all required fields."})
		return
	}

	logrus.Printf("Received note data: SectionID=%d, Header='%s', Content='%s'", req.SectionID, req.Header, req.Content)

	if req.Header == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Note title is required"})
		return
	}

	section, err := c.DB.GetSectionByID(req.SectionID, userID)
	if err != nil || section.ID == 0 {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Invalid section"})
		return
	}

	note := models.Note{
		SectionID: req.SectionID,
		UserID:    userID,
		Header:    req.Header,
		Content:   req.Content,
	}

	noteID, err := c.DB.CreateNote(note)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create note. Please try again."})
		return
	}

	note.ID = noteID
	ctx.JSON(http.StatusOK, gin.H{"success": true, "note": note})
}

func (c *Controller) EditNote(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	noteIDParam := ctx.Param("id")
	noteID, err := strconv.Atoi(noteIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	existingNote, err := c.DB.GetNoteByID(noteID, userID)
	if err != nil || existingNote.ID == 0 {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Note not found"})
		return
	}

	var req struct {
		Header  string `json:"header" binding:"required"`
		Content string `json:"content"`
	}

	if ctx.Request.Method == "PUT" {
		if err := ctx.ShouldBindJSON(&req); err != nil || req.Header == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please fill out all required fields."})
			return
		}
	} else {
		if err := ctx.ShouldBind(&req); err != nil || req.Header == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please fill out all required fields."})
			return
		}
	}

	updatedNote := models.Note{
		ID:      noteID,
		UserID:  userID,
		Header:  req.Header,
		Content: req.Content,
	}

	err = c.DB.EditNote(updatedNote)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to edit note. Please try again."})
		return
	}

	updatedNote, _ = c.DB.GetNoteByID(noteID, userID)
	ctx.JSON(http.StatusOK, gin.H{"success": true, "note": updatedNote})
}

func (c *Controller) DeleteNote(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	noteIDParam := ctx.Param("id")
	noteID, err := strconv.Atoi(noteIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	existingNote, err := c.DB.GetNoteByID(noteID, userID)
	if err != nil || existingNote.ID == 0 {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Note not found"})
		return
	}

	err = c.DB.DeleteNote(noteID, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete note"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

func (c *Controller) CreateSection(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if ctx.Request.Method == "PUT" {
		if err := ctx.ShouldBindJSON(&req); err != nil || req.Name == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please provide a valid section name."})
			return
		}
	} else {
		if err := ctx.ShouldBind(&req); err != nil || req.Name == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please provide a valid section name."})
			return
		}
	}

	section := models.NoteSection{
		UserID: userID,
		Name:   req.Name,
	}

	sectionID, err := c.DB.CreateSection(section)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create section. Please try again."})
		return
	}

	section.ID = sectionID
	ctx.JSON(http.StatusOK, gin.H{"success": true, "section": section})
}

func (c *Controller) EditSection(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	sectionIDParam := ctx.Param("id")
	sectionID, err := strconv.Atoi(sectionIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid section ID"})
		return
	}

	existingSection, err := c.DB.GetSectionByID(sectionID, userID)
	if err != nil || existingSection.ID == 0 {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Section not found"})
		return
	}

	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if ctx.Request.Method == "PUT" {
		if err := ctx.ShouldBindJSON(&req); err != nil || req.Name == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please provide a valid section name."})
			return
		}
	} else {
		if err := ctx.ShouldBind(&req); err != nil || req.Name == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please provide a valid section name."})
			return
		}
	}

	updatedSection := models.NoteSection{
		ID:     sectionID,
		UserID: userID,
		Name:   req.Name,
	}

	err = c.DB.EditSection(updatedSection)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to edit section. Please try again."})
		return
	}

	updatedSection, _ = c.DB.GetSectionByID(sectionID, userID)
	ctx.JSON(http.StatusOK, gin.H{"success": true, "section": updatedSection})
}

func (c *Controller) DeleteSection(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	sectionIDParam := ctx.Param("id")
	sectionID, err := strconv.Atoi(sectionIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid section ID"})
		return
	}

	existingSection, err := c.DB.GetSectionByID(sectionID, userID)
	if err != nil || existingSection.ID == 0 {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Section not found"})
		return
	}

	err = c.DB.DeleteSection(sectionID, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete section"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

func (c *Controller) GetNoteJSON(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")
	noteIDParam := ctx.Param("id")
	noteID, err := strconv.Atoi(noteIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	note, err := c.DB.GetNoteByID(noteID, userID)
	if err != nil || note.ID == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}

	ctx.JSON(http.StatusOK, note)
}

// Todo List Controllers
func (c *Controller) CreateTodoList(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please provide a valid todo list name."})
		return
	}

	if req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Todo list name is required"})
		return
	}

	todoList := models.TodoList{
		UserID: userID,
		Name:   req.Name,
	}

	todoListID, err := c.DB.CreateTodoList(todoList)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create todo list. Please try again."})
		return
	}

	todoList.ID = todoListID
	ctx.JSON(http.StatusOK, gin.H{"success": true, "todoList": todoList})
}

func (c *Controller) CreateTodoItem(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	var req struct {
		TodoListID int    `json:"todo_list_id" binding:"required"`
		Content    string `json:"content" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Printf("Todo item JSON bind error: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input. Please fill out all required fields."})
		return
	}

	logrus.Printf("Received todo item data: TodoListID=%d, Content='%s'", req.TodoListID, req.Content)

	if req.Content == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Todo item content is required"})
		return
	}

	item := models.TodoItem{
		TodoListID: req.TodoListID,
		UserID:     userID,
		Content:    req.Content,
		Completed:  false,
	}

	itemID, err := c.DB.CreateTodoItem(item)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create todo item. Please try again."})
		return
	}

	item.ID = itemID
	ctx.JSON(http.StatusOK, gin.H{"success": true, "item": item})
}

func (c *Controller) UpdateTodoItem(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	itemIDParam := ctx.Param("id")
	itemID, err := strconv.Atoi(itemIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo item ID"})
		return
	}

	var req struct {
		Content   string `json:"content"`
		Completed bool   `json:"completed"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	item := models.TodoItem{
		ID:        itemID,
		UserID:    userID,
		Content:   req.Content,
		Completed: req.Completed,
	}

	err = c.DB.UpdateTodoItem(item)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to update todo item. Please try again."})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

func (c *Controller) DeleteTodoList(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	todoListIDParam := ctx.Param("id")
	todoListID, err := strconv.Atoi(todoListIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo list ID"})
		return
	}

	err = c.DB.DeleteTodoList(todoListID, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete todo list"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

func (c *Controller) DeleteTodoItem(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")

	itemIDParam := ctx.Param("id")
	itemID, err := strconv.Atoi(itemIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo item ID"})
		return
	}

	err = c.DB.DeleteTodoItem(itemID, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete todo item"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}
