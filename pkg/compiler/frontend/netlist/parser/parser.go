package parser

import (
	"context"
	"fmt"
	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/netlist/lexer"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/source"
	"strings"
)

type Options struct {
	// FirstLineIsTitle selects traditional SPICE deck mode. Leave false for
	// library files and snippets whose first line is an actual statement.
	FirstLineIsTitle bool
	// RequireEnd reports a missing root .END. Library files need not have one.
	RequireEnd bool
	// PreprocessorPolicy overrides physical-line syntax; nil selects the default.
	PreprocessorPolicy *preprocessor.Policy
}

type Result struct {
	Document    *ast.Document   `json:"document"`
	Diagnostics diagnostic.List `json:"diagnostics,omitempty"`
}

type parser struct {
	line source.Fragment
	ds   diagnostic.List
}

func (p *parser) report(severity diagnostic.Severity, code, message string, span source.Span) {
	p.ds = append(p.ds, diagnostic.Diagnostic{Severity: severity, Code: code, Message: message, Span: span})
}
func (p *parser) fail(code, message string, span source.Span) {
	p.report(diagnostic.Error, code, message, span)
}
func (p *parser) warn(code, message string, span source.Span) {
	p.report(diagnostic.Warning, code, message, span)
}

// Parse builds a partial AST even when syntax errors are found. Consumers must
// check Diagnostics.HasErrors before using the result for compilation.
func Parse(ctx context.Context, src *source.Source, opt Options) (Result, error) {
	prepared, err := preprocessor.Process(ctx, src, preprocessor.Options{
		FirstLineIsTitle: opt.FirstLineIsTitle,
		Policy:           opt.PreprocessorPolicy,
	})
	if err != nil {
		return Result{}, err
	}
	return ParsePreprocessed(ctx, prepared, opt.RequireEnd)
}

// ParsePreprocessed consumes the output of an independent preprocessing pass.
// Diagnostics and physical source attribution are carried into the AST.
func ParsePreprocessed(ctx context.Context, prepared preprocessor.Result, requireEnd bool) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	src := prepared.Source
	if src == nil {
		return Result{}, fmt.Errorf("nil preprocessed source")
	}
	doc := &ast.Document{File: src.Name(), Title: prepared.Title, Statements: []ast.Statement{}}
	lines := prepared.Lines
	p := parser{ds: append(diagnostic.List(nil), prepared.Diagnostics...)}
	type frame struct {
		sub  *ast.Subcircuit
		span source.Span
	}
	var stack []frame
	ended := false
	for _, line := range lines {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		p.line = line
		tokens, ds := lexer.Scan(line)
		p.ds = append(p.ds, ds...)
		if len(tokens) == 0 {
			continue
		}
		span := line.Span(0, len(line.Text))
		keyword := strings.ToUpper(tokens[0].Text)
		if ended {
			p.fail("after-end", "statement after root .END", span)
			continue
		}
		if keyword == ".ENDS" {
			if len(stack) == 0 {
				p.fail("orphan-ends", ".ENDS without matching .SUBCKT", span)
				continue
			}
			f := stack[len(stack)-1]
			if len(tokens) > 2 {
				p.fail("invalid-ends", ".ENDS takes at most one name", span)
			}
			if len(tokens) > 1 && !strings.EqualFold(tokens[1].Text, f.sub.Name) {
				p.fail("mismatched-ends", ".ENDS name does not match "+f.sub.Name, tokens[1].Span)
			}
			f.sub.End = &span
			stack = stack[:len(stack)-1]
			continue
		}
		st := p.statement(tokens, line.Text, span)
		if keyword == ".END" {
			if len(stack) > 0 {
				p.fail("nested-end", ".END inside a subcircuit", span)
				continue
			}
			ended = true
		}
		if len(stack) == 0 {
			doc.Statements = append(doc.Statements, st)
		} else {
			parent := stack[len(stack)-1].sub
			parent.Body = append(parent.Body, st)
		}
		if st.Subcircuit != nil {
			stack = append(stack, frame{st.Subcircuit, span})
		}
	}
	for i := len(stack) - 1; i >= 0; i-- {
		p.fail("unclosed-subcircuit", "missing .ENDS for "+stack[i].sub.Name, stack[i].span)
	}
	if requireEnd && !ended {
		p.fail("missing-end", "missing root .END", src.Span(len(src.Text()), len(src.Text())))
	}
	return Result{Document: doc, Diagnostics: p.ds}, nil
}

func (p *parser) expr(tokens []token.Token) *ast.Expression {
	if len(tokens) == 0 {
		return nil
	}
	f := p.line.Slice(tokens[0].Start, tokens[len(tokens)-1].End)
	return &ast.Expression{Text: f.Text, Span: f.Span(0, len(f.Text)), Fragment: f}
}

func words(tokens []token.Token) []string {
	a := make([]string, len(tokens))
	for i, t := range tokens {
		a[i] = t.Text
	}
	return a
}

func marker(t token.Token) bool {
	return strings.EqualFold(t.Text, "PARAMS:") || strings.EqualFold(t.Text, "PARAM:")
}
func assignment(t []token.Token, i int) bool {
	return i+1 < len(t) && t[i].Kind == token.Word && t[i+1].Kind == token.Assign
}
func paramStart(t []token.Token) int {
	for i, v := range t {
		if marker(v) || assignment(t, i) {
			return i
		}
	}
	return len(t)
}

func (p *parser) parameters(t []token.Token, span source.Span) []ast.Parameter {
	if len(t) > 0 && marker(t[0]) {
		t = t[1:]
	}
	if len(t) == 0 {
		p.fail("missing-parameter", "expected parameter assignment", span)
		return nil
	}
	var out []ast.Parameter
	for i := 0; i < len(t); {
		if !assignment(t, i) {
			p.fail("invalid-parameter", "expected name=value", t[i].Span)
			i++
			continue
		}
		j := i + 2
		for j < len(t) && !assignment(t, j) {
			j++
		}
		if j == i+2 || t[i+2].Kind == token.Assign {
			p.fail("missing-value", "missing parameter value for "+t[i].Text, t[i].Span)
		} else {
			value := p.expr(t[i+2 : j])
			out = append(out, ast.Parameter{Name: t[i].Text, Value: *value, Span: source.Span{Start: t[i].Span.Start, End: value.Span.End}})
		}
		i = j
	}
	return out
}

func (p *parser) statement(t []token.Token, raw string, span source.Span) ast.Statement {
	s := ast.Statement{Span: span, Raw: raw, Tokens: t}
	name := strings.ToUpper(t[0].Text)
	args := t[1:]
	if !strings.HasPrefix(name, ".") {
		s.Kind = ast.ElementKind
		s.Element = p.element(t, span)
		if s.Element == nil {
			s.Kind = ast.ExtensionKind
		}
		return s
	}
	s.Directive = &ast.Directive{Name: name, Arguments: args}
	switch name {
	case ".SUBCKT":
		s.Kind = ast.SubcircuitKind
		if len(args) == 0 {
			p.fail("missing-subcircuit-name", ".SUBCKT requires a name", span)
			return s
		}
		i := paramStart(args[1:]) + 1
		sub := &ast.Subcircuit{Name: args[0].Text, Ports: words(args[1:i]), Body: []ast.Statement{}}
		if i < len(args) {
			sub.Parameters = p.parameters(args[i:], span)
		}
		s.Subcircuit = sub
	case ".PARAM":
		s.Kind = ast.ParameterKind
		s.Parameters = p.parameters(args, span)
	case ".MODEL":
		s.Kind = ast.ModelKind
		if len(args) < 2 {
			p.fail("invalid-model", ".MODEL requires name and type", span)
			return s
		}
		typ := args[1].Text
		fields := args[2:]
		if i := strings.IndexByte(typ, '('); i >= 0 {
			field := args[1]
			field = token.New(field.Kind, p.line, field.Start+i, field.End)
			fields = append([]token.Token{field}, fields...)
			typ = typ[:i]
		}
		if typ == "" {
			p.fail("missing-model-type", ".MODEL requires a type", args[1].Span)
		}
		s.Model = &ast.Model{Name: args[0].Text, Type: typ, Fields: fields}
	case ".INC", ".INCLUDE":
		s.Kind = ast.IncludeKind
		if len(args) != 1 || args[0].Kind == token.Assign {
			p.fail("invalid-include", ".INCLUDE requires one file path", span)
			return s
		}
		path := args[0].Text
		if len(path) >= 2 && ((path[0] == '"' && path[len(path)-1] == '"') || (path[0] == '\'' && path[len(path)-1] == '\'')) {
			path = path[1 : len(path)-1]
		}
		if path == "" {
			p.fail("empty-include", "include path is empty", args[0].Span)
		}
		s.Include = &ast.Include{Path: path}
	case ".LIB", ".ENDL":
		s.Kind = ast.LibraryKind
		if name == ".LIB" && len(args) == 0 {
			p.fail("invalid-library", ".LIB requires arguments", span)
		}
	case ".OP", ".DC", ".AC", ".TRAN", ".NOISE", ".TF", ".FOUR", ".SENS", ".STEP", ".MC":
		s.Kind = ast.AnalysisKind
		minimum := map[string]int{".DC": 4, ".AC": 4, ".TRAN": 2, ".NOISE": 6, ".TF": 2, ".FOUR": 2, ".SENS": 1, ".STEP": 1, ".MC": 1}[name]
		if len(args) < minimum {
			p.fail("invalid-analysis", name+" has too few arguments", span)
		}
	case ".END":
		s.Kind = ast.EndKind
		if len(args) != 0 {
			p.fail("invalid-end", ".END takes no arguments", span)
		}
	case ".TITLE":
		s.Kind = ast.DirectiveKind
	case ".FUNC", ".OPTIONS", ".OPTION", ".PROBE", ".PRINT", ".PLOT", ".SAVE", ".IC", ".NODESET", ".TEMP", ".GLOBAL", ".MEAS", ".MEASURE", ".ALIASES", ".ENDALIASES", ".WATCH", ".VECTOR", ".STIMULUS", ".DATA", ".ENDDATA":
		s.Kind = ast.DirectiveKind
	default:
		s.Kind = ast.ExtensionKind
		p.warn("unknown-directive", "unrecognized directive retained: "+name, span)
	}
	return s
}

func (p *parser) element(t []token.Token, span source.Span) *ast.Element {
	name := t[0].Text
	if len(name) < 2 {
		p.fail("invalid-element", "expected element instance name", t[0].Span)
		return nil
	}
	prefix := strings.ToUpper(name[:1])
	a := t[1:]
	e := &ast.Element{Name: name, Prefix: prefix}
	if prefix == "X" {
		i := paramStart(a)
		if i < 1 {
			p.fail("invalid-instance", "subcircuit instance requires a target", span)
			return e
		}
		e.Nodes = words(a[:i-1])
		e.Target = a[i-1].Text
		if i < len(a) {
			e.Parameters = p.parameters(a[i:], span)
		}
		return e
	}
	// Only fixed, unambiguous terminal counts are decoded. Optional substrate
	// terminals and dialect-specific devices retain their original fields.
	count, ok := map[string]int{"R": 2, "C": 2, "L": 2, "V": 2, "I": 2, "D": 2, "E": 2, "G": 2, "F": 2, "H": 2, "B": 2, "S": 4, "W": 2, "M": 4, "J": 3, "T": 4}[prefix]
	if !ok {
		if strings.Contains("QKUXOZ", prefix) {
			e.Fields = a
			return e
		}
		p.warn("unknown-element", "unrecognized element designator retained: "+prefix, span)
		return nil
	}
	if len(a) < count+1 {
		p.fail("invalid-element", fmt.Sprintf("%s requires at least %d terminals and device fields", name, count), span)
		e.Fields = a
		return e
	}
	e.Nodes = words(a[:count])
	rest := a[count:]
	e.Fields = rest
	switch prefix {
	case "R", "C", "L":
		e.Value = p.expr(rest[:1])
	case "D":
		e.Target = rest[0].Text
	}
	return e
}
