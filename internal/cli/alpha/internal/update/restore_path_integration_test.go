//go:build integration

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

package update

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"sigs.k8s.io/kubebuilder/v4/internal/cli/alpha/internal/update/helpers"
)

var _ = Describe("Squashing with --restore-path", func() {
	const workflows = ".github/workflows"

	writeWorkflows := func(files map[string]string) {
		GinkgoHelper()
		Expect(os.MkdirAll(workflows, 0o755)).To(Succeed())
		for name, content := range files {
			Expect(os.WriteFile(filepath.Join(workflows, name), []byte(content), 0o600)).To(Succeed())
		}
	}

	BeforeEach(func() {
		GinkgoT().Chdir(GinkgoT().TempDir())
		GinkgoT().Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	})

	DescribeTable("keeps the exact workflow tree from the base branch", func(base, merged map[string]string) {
		By("committing the original project on main")
		writeWorkflows(base)
		Expect(os.WriteFile("PROJECT", []byte("before"), 0o600)).To(Succeed())
		initializeGitRepo(".")

		By("committing the merged scaffold on a separate branch")
		Expect(helpers.GitCmd(nil, "checkout", "-b", "merged").Run()).To(Succeed())
		Expect(os.RemoveAll(workflows)).To(Succeed())
		writeWorkflows(merged)
		Expect(os.WriteFile("PROJECT", []byte("after"), 0o600)).To(Succeed())
		Expect(helpers.GitCmd(nil, "add", "--all").Run()).To(Succeed())
		Expect(helpers.GitCmd(nil, "commit", "-m", "merged scaffold").Run()).To(Succeed())

		By("checking that only the project update reaches the output branch")
		opts := Update{FromBranch: "main", MergeBranch: "merged", OutputBranch: "out", RestorePath: []string{workflows}}
		Expect(opts.squashToOutputBranch(false)).To(Succeed())
		changed, err := helpers.GitCmd(nil, "diff", "--name-only", "main", "out").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(changed)).To(Equal("PROJECT\n"))
		Expect(helpers.GitCmd(nil, "status", "--porcelain").Output()).To(BeEmpty())
	},
		Entry("with modified, removed, new and custom workflows",
			map[string]string{"test-chart.yml": "old", "removed.yml": "old", "custom.yml": "user"},
			map[string]string{"test-chart.yml": "new", "added.yml": "new", "custom.yml": "user"}),
		Entry("when the merge adds the directory", nil, map[string]string{"added.yml": "new"}),
		Entry("when the merge removes the directory", map[string]string{"custom.yml": "user"}, nil),
		Entry("when neither branch has the directory", nil, nil),
	)
})
