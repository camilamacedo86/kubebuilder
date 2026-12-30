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

package v1alpha

import (
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/afero"
	"sigs.k8s.io/yaml"

	"sigs.k8s.io/kubebuilder/v4/pkg/config"
	cfgv3 "sigs.k8s.io/kubebuilder/v4/pkg/config/v3"
	"sigs.k8s.io/kubebuilder/v4/pkg/machinery"
)

var _ = Describe("editSubcommand", func() {
	var (
		subCmd *editSubcommand
		cfg    config.Config
		fs     machinery.Filesystem
	)

	BeforeEach(func() {
		subCmd = &editSubcommand{}
		cfg = cfgv3.New()
		fs = machinery.Filesystem{FS: afero.NewMemMapFs()}
		Expect(subCmd.InjectConfig(cfg)).To(Succeed())
	})

	It("should require cliVersion to be set in PROJECT file", func() {
		err := subCmd.PreScaffold(fs)

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("must manually upgrade your project"))
		Expect(err.Error()).To(ContainSubstring("cliVersion"))
	})

	It("should succeed when cliVersion is set", func() {
		Expect(cfg.SetCliVersion("v4.0.0")).To(Succeed())

		err := subCmd.PreScaffold(fs)

		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("runs the generated update step with the selected workflow permissions",
		func(workflowToken, expectedArgs string) {
			Expect(cfg.SetCliVersion("v4.16.0")).To(Succeed())
			Expect(subCmd.Scaffold(fs)).To(Succeed())
			data, err := afero.ReadFile(fs.FS, ".github/workflows/auto_update.yml")
			Expect(err).NotTo(HaveOccurred())
			var workflow struct {
				Jobs map[string]struct {
					Steps []struct {
						Env map[string]string
						Run string
					}
				}
			}
			Expect(yaml.Unmarshal(data, &workflow)).To(Succeed())
			steps := workflow.Jobs["auto-update"].Steps
			Expect(steps).NotTo(BeEmpty())
			update := steps[len(steps)-1]
			Expect(update.Env["GH_TOKEN"]).To(Equal("${{ secrets.GITHUB_TOKEN }}"))
			Expect(update.Env["KUBEBUILDER_WORKFLOW_TOKEN"]).To(Equal("${{ secrets.KUBEBUILDER_WORKFLOW_TOKEN }}"))

			By("checking the update arguments without contacting GitHub")
			cmd := exec.Command("bash", "-e")
			cmd.Env = []string{"KUBEBUILDER_WORKFLOW_TOKEN=" + workflowToken}
			cmd.Stdin = strings.NewReader(`kubebuilder() { echo "kubebuilder $*"; }
` + update.Run)
			output, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(output))
			Expect(string(output)).To(Equal("kubebuilder alpha update " + expectedArgs + "\n"))
		},
		Entry("preserves workflows with the built-in token", "",
			"--force --push --open-gh-issue --restore-path .github/workflows"),
		Entry("merges workflows with a workflow token", "workflow-token", "--force --push --open-gh-issue"),
	)
})
