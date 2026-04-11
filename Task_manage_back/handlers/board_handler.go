package handlers

import (
	"net/http"
	"task-manage-back/config"
	"task-manage-back/models"

	"github.com/gin-gonic/gin"
)

func CreateBoard(c *gin.Context) {
	var board models.Board
	if err := c.ShouldBindJSON(&board); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&board)
	c.JSON(http.StatusCreated, board)
}

func GetBoards(c *gin.Context) {
	var boards []models.Board
	config.DB.Preload("Tasks").Find(&boards)
	c.JSON(http.StatusOK, boards)
}

func GetBoardByID(c *gin.Context) {
	var board models.Board
	if err := config.DB.Preload("Tasks").First(&board, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Board not found"})
		return
	}
	c.JSON(http.StatusOK, board)
}

func UpdateBoard(c *gin.Context) {
	var board models.Board
	if err := config.DB.First(&board, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Board not found"})
		return
	}
	var input models.Board
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Model(&board).Updates(input)
	c.JSON(http.StatusOK, board)
}

func DeleteBoard(c *gin.Context) {
	var board models.Board
	if err := config.DB.First(&board, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Board not found"})
		return
	}
	config.DB.Delete(&board)
	c.Status(http.StatusNoContent)
}
