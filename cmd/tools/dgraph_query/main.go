package main

import (
	"context"
	"flag"
	"fmt"

	"podcast/config"
	"podcast/pkg/dgraph"
)

func main() {
	configFile := flag.String("f", "config.yaml", "配置文件路径")
	name := flag.String("name", "", "按 name 精确查询")
	typeName := flag.String("type", "", "按类型查询")
	flag.Parse()

	cfg, err := config.LoadAppConfig(*configFile)
	if err != nil {
		panic(err)
	}
	d, err := dgraph.New(cfg.Database.Dgraph)
	if err != nil {
		panic(err)
	}
	defer d.Close()
	ctx := context.Background()

	var dql string
	switch {
	case *name != "":
		dql = fmt.Sprintf(`{ q(func: eq(name, %q)) { uid expand(_all_) { uid name } } }`, *name)
	case *typeName != "":
		dql = fmt.Sprintf(`{ q(func: rel(dgraph.type, eq: %q), first: 10) { uid name } }`, *typeName)
	default:
		panic("need -name or -type")
	}
	resp, err := d.Query(ctx, dql)
	if err != nil {
		panic(err)
	}
	for _, n := range resp.Nodes {
		fmt.Printf("%s | %s | %s | %d edges\n", n.Uid, n.Name, n.DgraphType, len(n.Predicates))
	}
	fmt.Printf("total edges: %d\n", len(resp.Edges))
	for _, e := range resp.Edges {
		fmt.Printf("  %s -> %s (%s)\n", e.Source, e.Target, e.Value)
	}
}
