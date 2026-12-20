// Copyright 2026 Sticky Pigeon contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package enterprise is this fork's own capability gate. Instead of reading the
// server licence it reports a fixed Enterprise level, so every capability up to
// Enterprise is available and Enterprise Advanced capabilities stay denied.
package enterprise

import (
	"errors"
	"fmt"

	"github.com/mattermost/mattermost/server/public/pluginapi"
)

// Level is a licence tier. Higher values include everything below them.
type Level int

const (
	LevelUnlicensed Level = iota
	LevelProfessional
	LevelEnterprise
	LevelEnterpriseAdvanced
)

// String is the tier's display name.
func (l Level) String() string {
	switch l {
	case LevelProfessional:
		return "Professional"
	case LevelEnterprise:
		return "Enterprise"
	case LevelEnterpriseAdvanced:
		return "Enterprise Advanced"
	}
	return "Unlicensed"
}

// Key is the stable identifier sent to clients (license_required).
func (l Level) Key() string {
	switch l {
	case LevelProfessional:
		return "professional"
	case LevelEnterprise:
		return "enterprise"
	case LevelEnterpriseAdvanced:
		return "enterprise_advanced"
	}
	return "unlicensed"
}

// Capability names a gated feature. Values are stable client-facing keys.
type Capability string

const (
	CapRemoteMCP            Capability = "remote_mcp"
	CapSemanticSearch       Capability = "semantic_search"
	CapMeetings             Capability = "meetings"
	CapSharedSkills         Capability = "shared_skills"
	CapChannelSummarization Capability = "channel_summarization"
	CapThreadSummarization  Capability = "thread_summarization"
	CapStateChangingTools   Capability = "state_changing_tools"
	CapModelFallback        Capability = "model_fallback"
	CapDictation            Capability = "dictation"
	CapToolApprovalPolicies Capability = "tool_approval_policies"
	CapProviderWebSearch    Capability = "provider_web_search"
	CapSovereignWebSearch   Capability = "sovereign_web_search"
	CapMCPServiceAccount    Capability = "mcp_service_account"
	CapMultipleLLMServices  Capability = "multiple_llm_services"
	CapMultiplayerChannels  Capability = "multiplayer_channels"
	CapChannelAutoReply     Capability = "channel_auto_reply"
	CapAttributeBasedAccess Capability = "attribute_based_access"
	CapAgentAccessControls  Capability = "agent_access_controls"
	CapTokenAccounting      Capability = "token_accounting"
)

// RequiredLevel is the lowest level that allows c.
func RequiredLevel(c Capability) Level {
	switch c {
	case CapThreadSummarization, CapChannelSummarization, CapMultiplayerChannels,
		CapProviderWebSearch, CapTokenAccounting, CapAgentAccessControls:
		return LevelProfessional
	case CapModelFallback, CapChannelAutoReply, CapAttributeBasedAccess:
		return LevelEnterpriseAdvanced
	}
	return LevelEnterprise
}

// DisplayName is the user-facing feature name for c.
func DisplayName(c Capability) string {
	switch c {
	case CapStateChangingTools:
		return "State-changing Mattermost tools"
	case CapMultiplayerChannels:
		return "Multiplayer agents in channels"
	case CapSemanticSearch:
		return "Semantic search"
	case CapMultipleLLMServices:
		return "Multiple LLM services"
	}
	return string(c)
}

// ErrNotLicensed is matched by errors.Is for every licence denial.
var ErrNotLicensed = errors.New("not licensed")

// LicenseError reports a capability the current level does not allow.
type LicenseError struct {
	Capability    Capability
	RequiredLevel Level
	CurrentLevel  Level
	// AgentLimit is set for an agent-cap denial instead of a capability.
	AgentLimit int
}

func (e *LicenseError) Error() string {
	if e.AgentLimit > 0 {
		return fmt.Sprintf("the AI agent limit (%d) for the %s level is reached; %s lifts it",
			e.AgentLimit, e.CurrentLevel, e.RequiredLevel)
	}
	return fmt.Sprintf("%s is available at %s and above (current level: %s)",
		DisplayName(e.Capability), e.RequiredLevel, e.CurrentLevel)
}

// Is makes errors.Is(err, ErrNotLicensed) true.
func (e *LicenseError) Is(target error) bool { return target == ErrNotLicensed }

// NewLicenseError builds the denial for c at the current level.
func NewLicenseError(c Capability, current Level) *LicenseError {
	return &LicenseError{Capability: c, RequiredLevel: RequiredLevel(c), CurrentLevel: current}
}

// AgentLimitFor returns the AI agent cap at l; capped is false when unlimited.
func AgentLimitFor(l Level) (limit int, capped bool) {
	switch {
	case l >= LevelEnterprise:
		return 0, false
	case l == LevelProfessional:
		return 3, true
	}
	return 1, true
}

// ServiceLimitFor returns the active LLM service cap at l; capped is false when unlimited.
func ServiceLimitFor(l Level) (limit int, capped bool) {
	if l >= LevelEnterprise {
		return 0, false
	}
	return 1, true
}

// AgentLimitError is returned when another AI agent would exceed the cap at l.
// RequiredLevel is the next level up, which raises the cap.
func AgentLimitError(l Level) error {
	limit, _ := AgentLimitFor(l)
	return &LicenseError{RequiredLevel: l + 1, CurrentLevel: l, AgentLimit: limit}
}

// LicenseChecker answers capability questions for one fixed level.
type LicenseChecker struct {
	level Level
}

// NewCheckerAt returns a checker pinned at l, for tests that inject a level.
func NewCheckerAt(l Level) *LicenseChecker { return &LicenseChecker{level: l} }

// NewLicenseChecker reports Enterprise regardless of the server licence. A nil
// client reports Unlicensed (fails closed).
func NewLicenseChecker(client *pluginapi.Client) *LicenseChecker {
	if client == nil {
		return &LicenseChecker{level: LevelUnlicensed}
	}
	return &LicenseChecker{level: LevelEnterprise}
}

// Level is the current level; a nil checker is Unlicensed.
func (c *LicenseChecker) Level() Level {
	if c == nil {
		return LevelUnlicensed
	}
	return c.level
}

// Allows reports whether the current level includes capability.
func (c *LicenseChecker) Allows(capability Capability) bool {
	return c.Level() >= RequiredLevel(capability)
}

// Check returns a *LicenseError when capability is not allowed.
func (c *LicenseChecker) Check(capability Capability) error {
	if c.Allows(capability) {
		return nil
	}
	return NewLicenseError(capability, c.Level())
}

// AgentLimit is AgentLimitFor at the current level.
func (c *LicenseChecker) AgentLimit() (int, bool) { return AgentLimitFor(c.Level()) }
