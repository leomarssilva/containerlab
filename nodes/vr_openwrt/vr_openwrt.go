// Copyright 2020 Nokia
// Licensed under the BSD 3-Clause License.
// SPDX-License-Identifier: BSD-3-Clause
package vr_openwrt

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/charmbracelet/log"
	clabconstants "github.com/srl-labs/containerlab/constants"
	clabnodes "github.com/srl-labs/containerlab/nodes"
	clabtypes "github.com/srl-labs/containerlab/types"
	clabutils "github.com/srl-labs/containerlab/utils"
)

var kindNames = []string{"openwrt"}

const (
	generateable          = true
	generateIfFormat      = "eth%d"
	startupConfigFileName = "startup-config"
)

// Register registers the node in the NodeRegistry.
func Register(r *clabnodes.NodeRegistry) {
	generateNodeAttributes := clabnodes.NewGenerateNodeAttributes(generateable, generateIfFormat)
	nrea := clabnodes.NewNodeRegistryEntryAttributes(nil, generateNodeAttributes, nil)

	r.Register(kindNames, func() clabnodes.Node {
		return new(vrOpenWrt)
	}, nrea)
}

type vrOpenWrt struct {
	clabnodes.DefaultNode
}

func (n *vrOpenWrt) Init(cfg *clabtypes.NodeConfig, opts ...clabnodes.NodeOption) error {
	// Init DefaultNode
	n.DefaultNode = *clabnodes.NewDefaultNode(n)

	n.Cfg = cfg
	for _, o := range opts {
		o(n)
	}

	// Add a simple bind-mount for the 'overlay' directory
	n.Cfg.Binds = append(n.Cfg.Binds,
		fmt.Sprint(filepath.Join(n.Cfg.LabDir, "overlay"), ":/overlay"),
	)

	return nil
}

func (n *vrOpenWrt) PreDeploy(_ context.Context, params *clabnodes.PreDeployParams) error {
	// Ensure the overlay directory exists
	clabutils.CreateDirectory(filepath.Join(n.Cfg.LabDir, "overlay"),
		clabconstants.PermissionsOpen)
	return nil
}

func (n *vrOpenWrt) PostDeploy(ctx context.Context, _ *clabnodes.PostDeployParams) error {
	log.FromContext(ctx).Infof("Running postdeploy actions for OpenWRT '%s' node", n.Cfg.ShortName)

	n.CopyStartupConfig(ctx)

	return nil
}

func (n *vrOpenWrt) CopyStartupConfig(ctx context.Context) error {
	if n.Cfg.StartupConfig == "" {
		return nil
	}

	log.FromContext(ctx).Infof("Copying startup-config to node '%s'", n.Cfg.ShortName)

	destConfigFile := filepath.Join(n.Cfg.LabDir, "overlay", startupConfigFileName)
	err := clabutils.CopyFile(ctx, n.Cfg.StartupConfig, destConfigFile, clabconstants.PermissionsFileDefault)

	if err != nil {
		return fmt.Errorf("failed to write startup-config file for node %q: %w", n.Cfg.ShortName, err)
	}

	return nil
}
