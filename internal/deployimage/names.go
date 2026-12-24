/*
Copyright 2026 The Kubernetes Authors.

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

package deployimage

import (
	"fmt"
	"strings"

	"sigs.k8s.io/kubebuilder/v4/pkg/model/resource"
)

// Names identifies a controller and its image variable in the manager.
type Names struct {
	Controller string
	ImageEnv   string
}

// NamesFor returns the names used by the controller and the manager manifest.
func NamesFor(controllerName, kind, group string, multiGroup bool) Names {
	return Names{
		Controller: resource.GetControllerName(controllerName, kind, group, multiGroup),
		ImageEnv:   imageEnv(controllerName, kind, group, multiGroup),
	}
}

// CheckConflict checks names shared across controller packages.
func (n Names) CheckConflict(other Names) error {
	if n.ImageEnv == other.ImageEnv {
		return fmt.Errorf("both use the image variable %s", n.ImageEnv)
	}
	if n.Controller == other.Controller {
		return fmt.Errorf("both register the controller name %q", n.Controller)
	}
	return nil
}

func imageEnv(controllerName, kind, group string, multiGroup bool) string {
	// Default controllers keep the original variable, even in multigroup projects.
	if controllerName == "" || controllerName == resource.DefaultControllerName(kind) {
		return strings.ToUpper(kind) + "_IMAGE"
	}
	if multiGroup {
		// Keep the separator for an empty group to distinguish custom names from default kinds.
		controllerName = group + "-" + controllerName
	}
	name := strings.NewReplacer("-", "_", ".", "_").Replace(controllerName)
	return strings.ToUpper(name) + "_IMAGE"
}
