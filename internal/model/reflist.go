package model

// Implements: SPEC-001, SPEC-051

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// RefList は "path#見出し" 形式の参照リスト。
// 見出しに ": " を含む参照 (例: doc.md#Phase 1: MVP) は YAML 上は
// 単一キーのマップとして解釈されるため、"key: value" に復元して読み込む。
type RefList []string

// UnmarshalYAML は "path#heading" 参照の ": " を含む見出しをスカラーとして復元する。
func (r *RefList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		return fmt.Errorf("line %d: ref list must be a sequence", node.Line)
	}
	out := make([]string, 0, len(node.Content))
	for _, item := range node.Content {
		s, err := refFromNode(item)
		if err != nil {
			return err
		}
		out = append(out, s)
	}
	*r = out
	return nil
}

func refFromNode(node *yaml.Node) (string, error) {
	switch node.Kind {
	case yaml.ScalarNode:
		return node.Value, nil
	case yaml.MappingNode:
		if len(node.Content) == 2 &&
			node.Content[0].Kind == yaml.ScalarNode && node.Content[1].Kind == yaml.ScalarNode {
			return node.Content[0].Value + ": " + node.Content[1].Value, nil
		}
	}
	return "", fmt.Errorf("line %d: invalid ref entry", node.Line)
}
