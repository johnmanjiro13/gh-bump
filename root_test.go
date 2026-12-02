package bump_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	bump "github.com/johnmanjiro13/gh-bump"
)

type mockBumper struct {
	repository         string
	isDraft            bool
	isPrerelease       bool
	discussionCategory string
	generateNotes      bool
	notes              string
	notesFilename      string
	target             string
	title              string
	assetFiles         []string
	bumpType           bump.BumpType
	suffix             string
	yes                bool
	sign               bool
}

func (b *mockBumper) Bump() error {
	return nil
}

func (b *mockBumper) WithRepository(repository string) error {
	b.repository = repository
	return nil
}

func (b *mockBumper) WithDraft() {
	b.isDraft = true
}

func (b *mockBumper) WithPrerelease() {
	b.isPrerelease = true
}

func (b *mockBumper) WithDiscussionCategory(category string) {
	b.discussionCategory = category
}

func (b *mockBumper) WithGenerateNotes() {
	b.generateNotes = true
}

func (b *mockBumper) WithNotes(notes string) {
	b.notes = notes
}

func (b *mockBumper) WithNotesFile(filename string) {
	b.notesFilename = filename
}

func (b *mockBumper) WithTitle(title string) {
	b.title = title
}

func (b *mockBumper) WithTarget(target string) {
	b.target = target
}

func (b *mockBumper) WithAssetFiles(files []string) {
	b.assetFiles = files
}

func (b *mockBumper) WithBumpType(s string) error {
	bumpType, err := bump.ParseBumpType(s)
	if err != nil {
		return err
	}
	b.bumpType = bumpType
	return nil
}

func (b *mockBumper) WithSuffix(suffix string) {
	b.suffix = suffix
}

func (b *mockBumper) WithYes() {
	b.yes = true
}

func (b *mockBumper) WithSign() {
	b.sign = true
}

func TestNew(t *testing.T) {
	tests := map[string]struct {
		command                string
		wantRepo               string
		wantDraft              bool
		wantPrerelease         bool
		wantDiscussionCategory string
		wantGenerateNotes      bool
		wantNotes              string
		wantNotesFilename      string
		wantTarget             string
		wantTitle              string
		wantAssetFiles         []string
		wantBumpType           bump.BumpType
		wantSuffix             string
		wantYes                bool
	}{
		"repository given": {
			command:  "bump -R johnmanjiro13/gh-bump",
			wantRepo: "johnmanjiro13/gh-bump",
		},
		"current repository": {
			command:  "bump",
			wantRepo: "",
		},
		"with draft": {
			command:   "bump --draft",
			wantDraft: true,
		},
		"with prerelease": {
			command:        "bump --prerelease",
			wantPrerelease: true,
		},
		"with discussion category": {
			command:                "bump --discussion-category category!",
			wantDiscussionCategory: "category!",
		},
		"with generate-notes": {
			command:           "bump --generate-notes",
			wantGenerateNotes: true,
		},
		"with notes": {
			command:   "bump --notes release",
			wantNotes: "release",
		},
		"with notes file": {
			command:           "bump --notes-file filename",
			wantNotesFilename: "filename",
		},
		"with target": {
			command:    "bump --target feature",
			wantTarget: "feature",
		},
		"with title": {
			command:   "bump -t test_title",
			wantTitle: "test_title",
		},
		"with asset files with comma": {
			command:        "bump --asset-files file1,file2",
			wantAssetFiles: []string{"file1", "file2"},
		},
		"with asset files with multiple flags": {
			command:        "bump --asset-files file1 --asset-files file2",
			wantAssetFiles: []string{"file1", "file2"},
		},
		"with bump type": {
			command:      "bump --bump-type major",
			wantBumpType: bump.Major,
		},
		"with suffix": {
			command:    "bump --suffix test",
			wantSuffix: "test",
		},
		"with yes": {
			command: "bump --yes",
			wantYes: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			bumper := &mockBumper{}
			cmd := bump.NewRootCmd(bumper)
			cmd.SetArgs(strings.Split(tt.command, " ")[1:])

			assert.NoError(t, cmd.Execute())
			assert.Equal(t, tt.wantRepo, bumper.repository)
			assert.Equal(t, tt.wantDraft, bumper.isDraft)
			assert.Equal(t, tt.wantPrerelease, bumper.isPrerelease)
			assert.Equal(t, tt.wantDiscussionCategory, bumper.discussionCategory)
			assert.Equal(t, tt.wantGenerateNotes, bumper.generateNotes)
			assert.Equal(t, tt.wantNotes, bumper.notes)
			assert.Equal(t, tt.wantNotesFilename, bumper.notesFilename)
			assert.Equal(t, tt.wantTarget, bumper.target)
			assert.Equal(t, tt.wantTitle, bumper.title)
			assert.Equal(t, tt.wantAssetFiles, bumper.assetFiles)
			assert.Equal(t, tt.wantBumpType, bumper.bumpType)
			assert.Equal(t, tt.wantSuffix, bumper.suffix)
			assert.Equal(t, tt.wantYes, bumper.yes)
		})
	}
}
