package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/config"
	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/src"
)

func main() {
	pulumi.Run(deploy)
}

func deploy(ctx *pulumi.Context) error {
	env, err := config.GetEnvironments(ctx.Stack())
	if err != nil {
		return err
	}
	return src.Infrastructure(ctx, env)
}
