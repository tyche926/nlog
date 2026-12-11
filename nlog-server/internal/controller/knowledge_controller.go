package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/tyche926/nlog/internal/pkg/errcode"
	"github.com/tyche926/nlog/internal/pkg/respond"
)

// KnowledgeController AI 知识库接口。
// v0.1 未接入 Milvus/Embedding，所有端点统一返回 501（决策见 docs/后端v0.1开发日志.md）。
type KnowledgeController struct{}

func NewKnowledgeController() *KnowledgeController { return &KnowledgeController{} }

func (ctl *KnowledgeController) NotImplemented(c *gin.Context) {
	respond.Fail(c, errcode.NotImplemented("AI 知识库功能将在后续版本提供"))
}

func (ctl *KnowledgeController) Stats(c *gin.Context)      { ctl.NotImplemented(c) }
func (ctl *KnowledgeController) Search(c *gin.Context)    { ctl.NotImplemented(c) }
func (ctl *KnowledgeController) Ask(c *gin.Context)       { ctl.NotImplemented(c) }
func (ctl *KnowledgeController) Rebuild(c *gin.Context)   { ctl.NotImplemented(c) }
func (ctl *KnowledgeController) TaskStatus(c *gin.Context) { ctl.NotImplemented(c) }
func (ctl *KnowledgeController) Reindex(c *gin.Context)   { ctl.NotImplemented(c) }
