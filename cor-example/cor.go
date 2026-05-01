package main

import (
	"errors"
	"fmt"
)

// Request is a simplified inbound "payment" or approval request.
type Request struct {
	Amount   int
	Currency string
	UserTier string
}

// Result is the outcome of handling (terminal success in this tutorial).
type Result struct {
	Approved bool
	Message  string
}

// Handler is one link in the chain: either handle the request or delegate to next.
type Handler interface {
	Handle(req Request) (Result, error)
	SetNext(h Handler)
}

// chainLink holds the next handler; concrete handlers embed it.
type chainLink struct {
	next Handler
}

func (c *chainLink) SetNext(h Handler) {
	c.next = h
}

func (c *chainLink) forward(req Request) (Result, error) {
	if c.next == nil {
		return Result{}, errors.New("cor: no next handler in chain")
	}
	return c.next.Handle(req)
}

// --- ValidationHandler: Amount must be positive ---
var ErrInvalidAmount = errors.New("cor: amount must be greater than zero")

type ValidationHandler struct {
	chainLink
}

func NewValidationHandler(next Handler) *ValidationHandler {
	return &ValidationHandler{chainLink: chainLink{next: next}}
}

func (h *ValidationHandler) Handle(req Request) (Result, error) {
	if req.Amount <= 0 {
		return Result{Approved: false, Message: "invalid amount"}, ErrInvalidAmount
	}
	return h.forward(req)
}

// --- LimitHandler: basic tier capped at 1000 ---
var ErrBasicLimitExceeded = errors.New("cor: basic tier exceeds amount limit")

type LimitHandler struct {
	chainLink
}

func NewLimitHandler(next Handler) *LimitHandler {
	return &LimitHandler{chainLink: chainLink{next: next}}
}

func (h *LimitHandler) Handle(req Request) (Result, error) {
	if req.UserTier == "basic" && req.Amount > 1000 {
		return Result{
			Approved: false,
			Message:  fmt.Sprintf("basic tier limit exceeded: %d > 1000", req.Amount),
		}, ErrBasicLimitExceeded
	}
	return h.forward(req)
}

// --- ApprovalHandler: terminal success ---
type ApprovalHandler struct {
	chainLink
}

func NewApprovalHandler(next Handler) *ApprovalHandler {
	return &ApprovalHandler{chainLink: chainLink{next: next}}
}

func (h *ApprovalHandler) Handle(req Request) (Result, error) {
	// Terminal handler: always succeeds; next is ignored if set.
	return Result{Approved: true, Message: "approved"}, nil
}

// BuildDefaultChain returns Validation -> Limit -> Approval (Approval has no next).
func BuildDefaultChain() Handler {
	approval := NewApprovalHandler(nil)
	limit := NewLimitHandler(approval)
	validation := NewValidationHandler(limit)
	return validation
}
