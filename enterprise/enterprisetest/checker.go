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

// Package enterprisetest holds test helpers that pin the enterprise gate to a
// chosen level.
package enterprisetest

import (
	"github.com/mattermost/mattermost-plugin-agents/v2/enterprise"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
)

// AllLevels lists every level, lowest first.
var AllLevels = []enterprise.Level{
	enterprise.LevelUnlicensed,
	enterprise.LevelProfessional,
	enterprise.LevelEnterprise,
	enterprise.LevelEnterpriseAdvanced,
}

// CheckerAt returns a checker pinned at level.
func CheckerAt(level enterprise.Level) *enterprise.LicenseChecker {
	return enterprise.NewCheckerAt(level)
}

var skuByLevel = map[enterprise.Level]string{
	enterprise.LevelProfessional:       model.LicenseShortSkuProfessional,
	enterprise.LevelEnterprise:         model.LicenseShortSkuEnterprise,
	enterprise.LevelEnterpriseAdvanced: model.LicenseShortSkuEnterpriseAdvanced,
}

// LicenseFor returns a server licence of the given level; nil for Unlicensed.
func LicenseFor(level enterprise.Level) *model.License {
	sku, ok := skuByLevel[level]
	if !ok {
		return nil
	}
	lic := &model.License{Features: &model.Features{}, SkuShortName: sku}
	lic.Features.SetDefaults()
	return lic
}

// LevelOf is the inverse of LicenseFor; a nil licence is Unlicensed.
func LevelOf(lic *model.License) enterprise.Level {
	if lic != nil {
		for level, sku := range skuByLevel {
			if lic.SkuShortName == sku {
				return level
			}
		}
	}
	return enterprise.LevelUnlicensed
}

// StubLicense makes api report a licence of the given level.
func StubLicense(api *plugintest.API, level enterprise.Level) {
	api.On("GetConfig").Return(&model.Config{}).Maybe()
	api.On("GetLicense").Return(LicenseFor(level)).Maybe()
}
