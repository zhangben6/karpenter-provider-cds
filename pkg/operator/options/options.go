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

package options

import (
	"context"
	"os"
)

// Options contains the configuration for the CDS provider
type Options struct {
	ClusterName        string
	ClusterID          string
	CDSEndpoint        string
	CDSRegion          string
	ConfigMapName      string
	ConfigMapNamespace string
}

// New creates a new Options from environment variables
func New() *Options {
	return &Options{
		ClusterName:        getEnvOrDefault("CLUSTER_NAME", ""),
		ClusterID:          getEnvOrDefault("CLUSTER_ID", ""),
		CDSEndpoint:        getEnvOrDefault("CDS_ENDPOINT", "https://cds-api.example.com"),
		CDSRegion:          getEnvOrDefault("CDS_REGION", "cn-hangzhou"),
		ConfigMapName:      getEnvOrDefault("CONFIG_MAP_NAME", "karpenter-cds-config"),
		ConfigMapNamespace: getEnvOrDefault("CONFIG_MAP_NAMESPACE", "karpenter"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

type contextKey struct{}

// ToContext adds the options to the context
func ToContext(ctx context.Context, opts *Options) context.Context {
	return context.WithValue(ctx, contextKey{}, opts)
}

// FromContext retrieves the options from the context
func FromContext(ctx context.Context) *Options {
	opts, ok := ctx.Value(contextKey{}).(*Options)
	if !ok {
		return New()
	}
	return opts
}
