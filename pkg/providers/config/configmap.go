/*
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package config

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/yaml"

	"github.com/karpenter/karpenter-provider-cds/pkg/operator/options"
)

// Config represents the configuration stored in ConfigMap
type Config struct {
	// SecurityGroupID is the security group to use for instances
	SecurityGroupID string `json:"securityGroupId"`

	// SubnetID is the subnet to use for instances
	SubnetID string `json:"subnetId"`

	// ImageID is the image to use for instances
	ImageID string `json:"imageId"`

	// KeyPairName is the SSH key pair name
	KeyPairName string `json:"keyPairName"`

	// UserData is the user data script to run on instance launch
	UserData string `json:"userData,omitempty"`

	// Tags are the tags to apply to instances
	Tags map[string]string `json:"tags,omitempty"`
}

// Provider provides configuration from ConfigMap
type Provider interface {
	GetConfig(context.Context) (*Config, error)
}

// DefaultProvider is the default implementation
type DefaultProvider struct {
	kubeClient client.Client
}

// NewProvider creates a new config provider
func NewProvider(kubeClient client.Client) *DefaultProvider {
	return &DefaultProvider{
		kubeClient: kubeClient,
	}
}

// GetConfig retrieves configuration from ConfigMap
func (p *DefaultProvider) GetConfig(ctx context.Context) (*Config, error) {
	opts := options.FromContext(ctx)
	logger := log.FromContext(ctx)

	configMap := &corev1.ConfigMap{}
	err := p.kubeClient.Get(ctx, types.NamespacedName{
		Name:      opts.ConfigMapName,
		Namespace: opts.ConfigMapNamespace,
	}, configMap)
	if err != nil {
		logger.Error(err, "Failed to get ConfigMap")
		return nil, fmt.Errorf("getting ConfigMap: %w", err)
	}

	configData, ok := configMap.Data["config"]
	if !ok {
		return nil, fmt.Errorf("config key not found in ConfigMap")
	}

	config := &Config{}
	if err := yaml.Unmarshal([]byte(configData), config); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	logger.Info("Successfully loaded configuration from ConfigMap")
	return config, nil
}
