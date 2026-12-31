// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package proxy

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClearEnv(t *testing.T) {
	const env = "GO_LIB_TEST_proxy"

	var session, systemd []string
	oldSession, oldSystemd := unsetSessionEnv, unsetSystemdEnv
	unsetSessionEnv = func(env string) { session = append(session, env) }
	unsetSystemdEnv = func(env string) { systemd = append(systemd, env) }
	defer func() {
		os.Unsetenv(env)
		unsetSessionEnv, unsetSystemdEnv = oldSession, oldSystemd
	}()

	os.Unsetenv(env)
	clearEnv(env)
	assert.Empty(t, session, "D-Bus must not hear of a variable nobody has set")
	assert.Empty(t, systemd)

	os.Setenv(env, "")
	clearEnv(env)
	assert.Empty(t, session, "D-Bus must not send an empty variable to systemd again")
	assert.Equal(t, []string{env}, systemd)

	os.Setenv(env, "http://localhost:8080")
	clearEnv(env)
	assert.Equal(t, []string{env}, session)
	_, ok := os.LookupEnv(env)
	assert.False(t, ok)
}
