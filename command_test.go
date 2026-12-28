/*
 * Copyright (c) 2021-present Fabien Potencier <fabien@symfony.com>
 *
 * This file is part of Symfony CLI project
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <http://www.gnu.org/licenses/>.
 */

package console

import (
	"errors"
	"flag"
	"io"
	"reflect"
	"strings"
	"testing"

	. "gopkg.in/check.v1"
)

type CommandSuite struct{}

var _ = Suite(&CommandSuite{})

func (cs *CommandSuite) TestCommandFlagParsing(c *C) {
	cases := []struct {
		testArgs        []string
		skipFlagParsing bool
		expectedErr     string
	}{
		// Test normal "not ignoring flags" flow
		{[]string{"test-cmd", "-break", "blah", "blah"}, false, "Incorrect usage: flag provided but not defined: -break"},

		{[]string{"test-cmd", "blah", "blah"}, true, ""},   // Test SkipFlagParsing without any args that look like flags
		{[]string{"test-cmd", "blah", "-break"}, true, ""}, // Test SkipFlagParsing with random flag arg
		{[]string{"test-cmd", "blah", "-help"}, true, ""},  // Test SkipFlagParsing with "special" help flag arg
	}

	for _, ca := range cases {
		app := &Application{}
		app.setup()
		set := flag.NewFlagSet("test", 0)
		c.Assert(set.Parse(ca.testArgs), IsNil)

		context := NewContext(app, set, nil)

		flagParsingMode := FlagParsingNormal
		if ca.skipFlagParsing {
			flagParsingMode = FlagParsingSkipped
		}

		command := Command{
			Name:        "test-cmd",
			Aliases:     []*Alias{{Name: "tc"}},
			Usage:       "this is for testing",
			Description: "testing",
			Action:      func(_ *Context) error { return nil },
			FlagParsing: flagParsingMode,
			Args: []*Arg{
				{Name: "my-arg", Slice: true},
			},
		}

		err := command.Run(context)

		if ca.expectedErr == "" {
			c.Assert(err, IsNil)
		} else {
			c.Assert(err, ErrorMatches, ca.expectedErr)
		}
		c.Assert(context.Args().Slice(), DeepEquals, ca.testArgs)
	}
}

func TestCommandUnknownFlagSuggestions(t *testing.T) {
	for _, tc := range []struct {
		arg, name, suggestion string
	}{
		{"--outpt=file", "outpt", "\n\nDid you mean this?\n    --output"},
		{"--destinaton", "destinaton", "\n\nDid you mean this?\n    --destination"},
		{"--form", "form", "\n\nDid you mean one of these?\n    --form-feed\n    --format"},
		{"--confg", "confg", "\n\nDid you mean this?\n    --config"},
		{"--debu", "debu", ""},
		{"-f", "f", ""},
		{"--unrelated", "unrelated", ""},
		{"--檔案型態", "檔案型態", "\n\nDid you mean this?\n    --檔案型別"},
		{"--完全無關", "完全無關", ""},
		{"--檔", "檔", ""},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			cmd := &Command{
				Name: "export",
				Flags: []Flag{
					&StringFlag{Name: "output", Aliases: []string{"destination", "o"}},
					&StringFlag{Name: "format"},
					&StringFlag{Name: "檔案型別"},
					&BoolFlag{Name: "form-feed"},
					&BoolFlag{Name: "debug", Hidden: true},
				},
			}
			app := &Application{
				Commands: []*Command{cmd},
				Flags:    []Flag{&StringFlag{Name: "config"}},
				Writer:   io.Discard,
			}
			set, err := app.parseArgs([]string{cmd.Name, tc.arg})
			if err != nil {
				t.Fatal(err)
			}
			err = cmd.Run(NewContext(app, set, nil))
			want := "Incorrect usage: flag provided but not defined: -" + tc.name + tc.suggestion
			if err == nil || err.Error() != want {
				t.Fatalf("got %v, want %q", err, want)
			}
		})
	}
}

func TestUnknownGlobalFlagSuggestion(t *testing.T) {
	app := &Application{
		Flags:  []Flag{&StringFlag{Name: "config"}},
		Writer: io.Discard,
	}
	app.setup()
	_, err := app.parseArgs([]string{"--confg=file"})
	want := "flag provided but not defined: -confg\n\nDid you mean this?\n    --config"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func TestCommand_Run_DoesNotOverwriteErrorFromBefore(t *testing.T) {
	app := &Application{
		Commands: []*Command{
			{
				Name: "bar",
				Before: func(c *Context) error {
					return errors.New("before error")
				},
				After: func(c *Context) error {
					return errors.New("after error")
				},
			},
		},
	}

	err := app.Run([]string{"foo", "bar"})
	if err == nil {
		t.Fatalf("expected to receive error from Run, got none")
	}

	if !strings.Contains(err.Error(), "before error") {
		t.Errorf("expected text of error from Before method, but got none in \"%v\"", err)
	}
	if !strings.Contains(err.Error(), "after error") {
		t.Errorf("expected text of error from After method, but got none in \"%v\"", err)
	}
}

func TestCaseInsensitiveCommandNames(t *testing.T) {
	app := Application{}
	app.ErrWriter = io.Discard
	projectList := &Command{Name: "project:LIST", Aliases: []*Alias{{Name: "FOO"}}}
	projectLink := &Command{Name: "PROJECT:link"}
	app.Commands = []*Command{
		projectList,
		projectLink,
	}

	app.setup()

	if c, _ := app.BestCommand("project:list"); c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	if c, _ := app.BestCommand("Project:lISt"); c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	if c, _ := app.BestCommand("project:link"); c != projectLink {
		t.Fatalf("expected project:link, got %v", c)
	}
	if c, _ := app.BestCommand("project:Link"); c != projectLink {
		t.Fatalf("expected project:link, got %v", c)
	}
	if c, _ := app.BestCommand("foo"); c != projectList {
		t.Fatalf("expected project:link, got %v", c)
	}
	if c, _ := app.BestCommand("FoO"); c != projectList {
		t.Fatalf("expected project:link, got %v", c)
	}
}

func TestFuzzyCommandNames(t *testing.T) {
	app := Application{}
	app.ErrWriter = io.Discard
	projectList := &Command{Name: "project:list"}
	projectLink := &Command{Name: "project:link"}
	app.Commands = []*Command{
		projectList,
		projectLink,
	}

	c, _ := app.BestCommand("project:list")
	if c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	c, _ = app.BestCommand("project:link")
	if c != projectLink {
		t.Fatalf("expected project:link, got %v", c)
	}
	c, _ = app.BestCommand("pro:list")
	if c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	c, _ = app.BestCommand("pro:lis")
	if c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	c, _ = app.BestCommand("p:lis")
	if c != projectList {
		t.Fatalf("expected project:list, got %v", c)
	}
	c, err := app.BestCommand("p:li")
	if c != nil {
		t.Fatalf("expected no matches, got %v", c)
	}
	if err == nil {
		t.Fatal("expected an error message, got none")
	}
	if !strings.Contains(err.Error(), `Command "p:li" is ambiguous`) {
		t.Fatalf("error message does not match, got %v", err.Error())
	}
}

func TestCommandWithNoNames(t *testing.T) {
	c := Command{
		Aliases: []*Alias{
			{},
			{Name: "foo"},
			{Name: "bar"},
		},
	}

	if got, expected := c.Names(), []string{"foo", "bar"}; len(got) != 2 {
		t.Fatalf("expected two names, got %v", len(got))
	} else if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}

	if name := c.PreferredName(); name != "foo, bar" {
		t.Fatalf(`expected "foo, bar", got "%v"`, name)
	}
}
