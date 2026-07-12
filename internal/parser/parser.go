package parser

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	go_bindings "github.com/tree-sitter/tree-sitter-go/bindings/go"
	python_bindings "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

type Node struct {
	ID         string
	Name       string
	Type       string
	FilePath   string
	StartLine  int
	EndLine    int
	SourceCode string
	Docstring  string
	Hash       string
	Embedding  []float32 // Vector embedding representation
}

type Edge struct {
	Source string
	Target string
	Type   string // "IMPORTS", "CALLS", "INHERITS", "DEFINES"
}

type Result struct {
	Nodes map[string]Node
	Edges []Edge
}

type Parser struct{}

func New() *Parser {
	return &Parser{}
}

// ParsePython parses Python code using tree-sitter-python
func (p *Parser) ParsePython(code string, filePath string) (*Result, error) {
	codeBytes := []byte(code)

	parser := tree_sitter.NewParser()
	defer parser.Close()

	lang := tree_sitter.NewLanguage(python_bindings.Language())
	if err := parser.SetLanguage(lang); err != nil {
		return nil, fmt.Errorf("failed to set python language: %w", err)
	}

	tree := parser.Parse(codeBytes, nil)
	defer tree.Close()

	res := &Result{
		Nodes: make(map[string]Node),
		Edges: []Edge{},
	}

	p.walk(tree.RootNode(), codeBytes, filePath, "", res)

	return res, nil
}

func (p *Parser) walk(node *tree_sitter.Node, code []byte, filePath string, parentID string, res *Result) {
	nodeType := node.Kind()

	switch nodeType {
	case "import_statement":
		p.extractImport(node, code, filePath, res)
	case "import_from_statement":
		p.extractImportFrom(node, code, filePath, res)
	case "class_definition":
		className := p.getChildTextByFieldName(node, "name", code)
		classID := filePath + "::" + className
		if parentID != "" {
			classID = parentID + "::" + className
		}

		startLine := int(node.StartPosition().Row) + 1
		endLine := int(node.EndPosition().Row) + 1
		source := string(code[int(node.StartByte()):int(node.EndByte())])
		docstring := p.extractDocstring(node, code)

		h := md5.Sum([]byte(source))
		hashStr := hex.EncodeToString(h[:])

		res.Nodes[classID] = Node{
			ID:         classID,
			Name:       className,
			Type:       "class",
			FilePath:   filePath,
			StartLine:  startLine,
			EndLine:    endLine,
			SourceCode: source,
			Docstring:  docstring,
			Hash:       hashStr,
		}

		if parentID == "" {
			res.Edges = append(res.Edges, Edge{Source: filePath, Target: classID, Type: "DEFINES"})
		} else {
			res.Edges = append(res.Edges, Edge{Source: parentID, Target: classID, Type: "DEFINES"})
		}

		bodyNode := node.ChildByFieldName("body")
		if bodyNode != nil {
			p.walk(bodyNode, code, filePath, classID, res)
		}
		return

	case "function_definition":
		funcName := p.getChildTextByFieldName(node, "name", code)
		funcID := filePath + "::" + funcName
		nodeRole := "function"
		if parentID != "" {
			funcID = parentID + "::" + funcName
			nodeRole = "method"
		}

		startLine := int(node.StartPosition().Row) + 1
		endLine := int(node.EndPosition().Row) + 1
		source := string(code[int(node.StartByte()):int(node.EndByte())])
		docstring := p.extractDocstring(node, code)

		h := md5.Sum([]byte(source))
		hashStr := hex.EncodeToString(h[:])

		res.Nodes[funcID] = Node{
			ID:         funcID,
			Name:       funcName,
			Type:       nodeRole,
			FilePath:   filePath,
			StartLine:  startLine,
			EndLine:    endLine,
			SourceCode: source,
			Docstring:  docstring,
			Hash:       hashStr,
		}

		if parentID == "" {
			res.Edges = append(res.Edges, Edge{Source: filePath, Target: funcID, Type: "DEFINES"})
		} else {
			res.Edges = append(res.Edges, Edge{Source: parentID, Target: funcID, Type: "DEFINES"})
		}

		bodyNode := node.ChildByFieldName("body")
		if bodyNode != nil {
			p.extractCalls(bodyNode, code, funcID, res)
		}
		return
	}

	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.walk(node.Child(i), code, filePath, parentID, res)
	}
}

func (p *Parser) getChildTextByFieldName(node *tree_sitter.Node, field string, code []byte) string {
	child := node.ChildByFieldName(field)
	if child != nil {
		return string(code[int(child.StartByte()):int(child.EndByte())])
	}
	return ""
}

func (p *Parser) extractDocstring(node *tree_sitter.Node, code []byte) string {
	body := node.ChildByFieldName("body")
	if body == nil || body.ChildCount() == 0 {
		return ""
	}
	firstStatement := body.Child(0)
	if firstStatement != nil && firstStatement.Kind() == "expression_statement" && firstStatement.ChildCount() > 0 {
		expr := firstStatement.Child(0)
		if expr != nil && expr.Kind() == "string" {
			val := string(code[int(expr.StartByte()):int(expr.EndByte())])
			val = strings.Trim(val, `"'` + "\n\r\t ")
			return val
		}
	}
	return ""
}

func (p *Parser) extractImport(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		child := node.Child(i)
		if child.Kind() == "dotted_name" {
			name := string(code[int(child.StartByte()):int(child.EndByte())])
			res.Edges = append(res.Edges, Edge{
				Source: filePath,
				Target: name,
				Type:   "IMPORTS",
			})
		}
	}
}

func (p *Parser) extractImportFrom(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	moduleNode := node.ChildByFieldName("module_name")
	if moduleNode == nil {
		return
	}
	moduleName := string(code[int(moduleNode.StartByte()):int(moduleNode.EndByte())])

	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		child := node.Child(i)
		if child.Kind() == "dotted_name" {
			importedName := string(code[int(child.StartByte()):int(child.EndByte())])
			res.Edges = append(res.Edges, Edge{
				Source: filePath,
				Target: moduleName + "::" + importedName,
				Type:   "IMPORTS",
			})
		}
	}
}

func (p *Parser) extractCalls(node *tree_sitter.Node, code []byte, callerID string, res *Result) {
	if node.Kind() == "call" {
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			funcName := ""
			if functionNode.Kind() == "identifier" {
				funcName = string(code[int(functionNode.StartByte()):int(functionNode.EndByte())])
			} else if functionNode.Kind() == "attribute" {
				attributeNode := functionNode.ChildByFieldName("attribute")
				if attributeNode != nil {
					funcName = string(code[int(attributeNode.StartByte()):int(attributeNode.EndByte())])
				}
			}

			if funcName != "" {
				res.Edges = append(res.Edges, Edge{
					Source: callerID,
					Target: funcName,
					Type:   "CALLS",
				})
			}
		}
	}

	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.extractCalls(node.Child(i), code, callerID, res)
	}
}

// ParseGo parses Go source files using tree-sitter-go
func (p *Parser) ParseGo(code string, filePath string) (*Result, error) {
	codeBytes := []byte(code)

	parser := tree_sitter.NewParser()
	defer parser.Close()

	lang := tree_sitter.NewLanguage(go_bindings.Language())
	if err := parser.SetLanguage(lang); err != nil {
		return nil, fmt.Errorf("failed to set Go language: %w", err)
	}

	tree := parser.Parse(codeBytes, nil)
	defer tree.Close()

	res := &Result{
		Nodes: make(map[string]Node),
		Edges: []Edge{},
	}

	p.walkGo(tree.RootNode(), codeBytes, filePath, "", res)

	return res, nil
}

func (p *Parser) walkGo(node *tree_sitter.Node, code []byte, filePath string, parentID string, res *Result) {
	nodeType := node.Kind()

	switch nodeType {
	case "import_declaration":
		p.extractGoImport(node, code, filePath, res)
		return
	case "type_declaration":
		p.extractGoType(node, code, filePath, res)
		return
	case "function_declaration":
		funcName := p.getChildTextByFieldName(node, "name", code)
		if funcName == "" {
			return
		}
		funcID := filePath + "::" + funcName

		startLine := int(node.StartPosition().Row) + 1
		endLine := int(node.EndPosition().Row) + 1
		source := string(code[int(node.StartByte()):int(node.EndByte())])
		docstring := p.getGoComment(node, code)

		h := md5.Sum([]byte(source))
		hashStr := hex.EncodeToString(h[:])

		res.Nodes[funcID] = Node{
			ID:         funcID,
			Name:       funcName,
			Type:       "function",
			FilePath:   filePath,
			StartLine:  startLine,
			EndLine:    endLine,
			SourceCode: source,
			Docstring:  docstring,
			Hash:       hashStr,
		}

		res.Edges = append(res.Edges, Edge{Source: filePath, Target: funcID, Type: "DEFINES"})

		bodyNode := node.ChildByFieldName("body")
		if bodyNode != nil {
			p.extractGoCalls(bodyNode, code, funcID, res)
		}
		return

	case "method_declaration":
		methodName := p.getChildTextByFieldName(node, "name", code)
		if methodName == "" {
			return
		}
		receiverType := p.getGoReceiverType(node, code)

		targetParentID := filePath
		methodID := filePath + "::" + methodName
		nodeRole := "function"

		if receiverType != "" {
			targetParentID = filePath + "::" + receiverType
			methodID = targetParentID + "::" + methodName
			nodeRole = "method"
		}

		startLine := int(node.StartPosition().Row) + 1
		endLine := int(node.EndPosition().Row) + 1
		source := string(code[int(node.StartByte()):int(node.EndByte())])
		docstring := p.getGoComment(node, code)

		h := md5.Sum([]byte(source))
		hashStr := hex.EncodeToString(h[:])

		res.Nodes[methodID] = Node{
			ID:         methodID,
			Name:       methodName,
			Type:       nodeRole,
			FilePath:   filePath,
			StartLine:  startLine,
			EndLine:    endLine,
			SourceCode: source,
			Docstring:  docstring,
			Hash:       hashStr,
		}

		res.Edges = append(res.Edges, Edge{Source: targetParentID, Target: methodID, Type: "DEFINES"})

		bodyNode := node.ChildByFieldName("body")
		if bodyNode != nil {
			p.extractGoCalls(bodyNode, code, methodID, res)
		}
		return
	}

	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.walkGo(node.Child(i), code, filePath, parentID, res)
	}
}

func (p *Parser) getGoComment(node *tree_sitter.Node, code []byte) string {
	prev := node.PrevSibling()
	if prev != nil && prev.Kind() == "comment" {
		return strings.Trim(string(code[int(prev.StartByte()):int(prev.EndByte())]), "/ \t\n\r*")
	}
	return ""
}

func (p *Parser) getGoReceiverType(methodNode *tree_sitter.Node, code []byte) string {
	recv := methodNode.ChildByFieldName("receiver")
	if recv == nil || recv.ChildCount() == 0 {
		return ""
	}
	return p.findFirstKindNodeText(recv, "type_identifier", code)
}

func (p *Parser) findFirstKindNodeText(node *tree_sitter.Node, kind string, code []byte) string {
	if node.Kind() == kind {
		return string(code[int(node.StartByte()):int(node.EndByte())])
	}
	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		text := p.findFirstKindNodeText(node.Child(i), kind, code)
		if text != "" {
			return text
		}
	}
	return ""
}

func (p *Parser) extractGoImport(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	p.findGoImports(node, code, filePath, res)
}

func (p *Parser) findGoImports(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	if node.Kind() == "import_spec" {
		count := node.ChildCount()
		for i := uint(0); i < count; i++ {
			child := node.Child(i)
			if child.Kind() == "interpreted_string_literal" || child.Kind() == "string_literal" {
				pathText := string(code[int(child.StartByte()):int(child.EndByte())])
				pathText = strings.Trim(pathText, `"` + "`" + ` ` + "\t")
				res.Edges = append(res.Edges, Edge{
					Source: filePath,
					Target: pathText,
					Type:   "IMPORTS",
				})
				return
			}
		}
		return
	}
	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.findGoImports(node.Child(i), code, filePath, res)
	}
}

func (p *Parser) extractGoType(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	p.findGoTypes(node, code, filePath, res)
}

func (p *Parser) findGoTypes(node *tree_sitter.Node, code []byte, filePath string, res *Result) {
	if node.Kind() == "type_spec" {
		typeName := p.getChildTextByFieldName(node, "name", code)
		if typeName == "" {
			return
		}
		typeID := filePath + "::" + typeName

		typeKind := "type"
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			if typeNode.Kind() == "struct_type" {
				typeKind = "struct"
			} else if typeNode.Kind() == "interface_type" {
				typeKind = "interface"
			}
		}

		startLine := int(node.StartPosition().Row) + 1
		endLine := int(node.EndPosition().Row) + 1
		source := string(code[int(node.StartByte()):int(node.EndByte())])
		docstring := p.getGoComment(node, code)

		h := md5.Sum([]byte(source))
		hashStr := hex.EncodeToString(h[:])

		res.Nodes[typeID] = Node{
			ID:         typeID,
			Name:       typeName,
			Type:       typeKind,
			FilePath:   filePath,
			StartLine:  startLine,
			EndLine:    endLine,
			SourceCode: source,
			Docstring:  docstring,
			Hash:       hashStr,
		}

		res.Edges = append(res.Edges, Edge{Source: filePath, Target: typeID, Type: "DEFINES"})
		return
	}
	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.findGoTypes(node.Child(i), code, filePath, res)
	}
}

func (p *Parser) extractGoCalls(node *tree_sitter.Node, code []byte, callerID string, res *Result) {
	if node.Kind() == "call_expression" {
		functionNode := node.ChildByFieldName("function")
		if functionNode != nil {
			funcName := ""
			if functionNode.Kind() == "identifier" {
				funcName = string(code[int(functionNode.StartByte()):int(functionNode.EndByte())])
			} else if functionNode.Kind() == "selector_expression" {
				fieldNode := functionNode.ChildByFieldName("field")
				if fieldNode != nil {
					funcName = string(code[int(fieldNode.StartByte()):int(fieldNode.EndByte())])
				}
			}

			if funcName != "" {
				res.Edges = append(res.Edges, Edge{
					Source: callerID,
					Target: funcName,
					Type:   "CALLS",
				})
			}
		}
	}

	count := node.ChildCount()
	for i := uint(0); i < count; i++ {
		p.extractGoCalls(node.Child(i), code, callerID, res)
	}
}
