package ast

import (
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/source"
)

type Kind string

const (
	ElementKind    Kind = "element"
	SubcircuitKind Kind = "subcircuit"
	ParameterKind  Kind = "parameter"
	ModelKind      Kind = "model"
	IncludeKind    Kind = "include"
	LibraryKind    Kind = "library"
	AnalysisKind   Kind = "analysis"
	EndKind        Kind = "end"
	DirectiveKind  Kind = "directive"
	ExtensionKind  Kind = "extension"
)

// Document preserves source order, hierarchy and unevaluated expressions.
type Document struct {
	File       string      `json:"file"`
	Title      string      `json:"title,omitempty"`
	Statements []Statement `json:"statements"`
}

// Statement is a tagged union. Exactly one corresponding payload is set
// for structured statements; generic directives/extensions retain Tokens.
type Statement struct {
	Kind       Kind          `json:"kind"`
	Span       source.Span   `json:"span"`
	Raw        string        `json:"raw"`
	Tokens     []token.Token `json:"tokens"`
	Element    *Element      `json:"element,omitempty"`
	Subcircuit *Subcircuit   `json:"subcircuit,omitempty"`
	Parameters []Parameter   `json:"parameters,omitempty"`
	Model      *Model        `json:"model,omitempty"`
	Include    *Include      `json:"include,omitempty"`
	Directive  *Directive    `json:"directive,omitempty"`
}

type Expression struct {
	Fragment source.Fragment `json:"-"`
	Text     string          `json:"text"`
	Span     source.Span     `json:"span"`
}

type Parameter struct {
	Name  string      `json:"name"`
	Value Expression  `json:"value"`
	Span  source.Span `json:"span"`
}

// Element retains unparsed device-specific fields rather than guessing
// their semantic meaning. Prefix is the uppercase SPICE designator.
type Element struct {
	Name       string        `json:"name"`
	Prefix     string        `json:"prefix"`
	Nodes      []string      `json:"nodes,omitempty"`
	Value      *Expression   `json:"value,omitempty"`
	Target     string        `json:"target,omitempty"`
	Parameters []Parameter   `json:"parameters,omitempty"`
	Fields     []token.Token `json:"fields,omitempty"`
}

type Subcircuit struct {
	Name       string       `json:"name"`
	Ports      []string     `json:"ports"`
	Parameters []Parameter  `json:"parameters,omitempty"`
	Body       []Statement  `json:"body"`
	End        *source.Span `json:"end,omitempty"`
}

type Model struct {
	Name   string        `json:"name"`
	Type   string        `json:"type"`
	Fields []token.Token `json:"fields,omitempty"`
}

type Include struct {
	Path string `json:"path"`
}

type Directive struct {
	Name      string        `json:"name"`
	Arguments []token.Token `json:"arguments,omitempty"`
}
