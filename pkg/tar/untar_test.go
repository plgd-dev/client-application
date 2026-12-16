// ************************************************************************
// Copyright (C) 2026 plgd.dev, s.r.o.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
// ************************************************************************

package tar_test

import (
	archiveTar "archive/tar"
	"bytes"
	"compress/gzip"
	"testing"

	"github.com/plgd-dev/client-application/pkg/tar"
	"github.com/stretchr/testify/require"
)

func archive(t *testing.T, name string) *bytes.Buffer {
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := archiveTar.NewWriter(gzw)
	data := []byte("data")
	require.NoError(t, tw.WriteHeader(&archiveTar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), Typeflag: archiveTar.TypeReg}))
	_, err := tw.Write(data)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gzw.Close())
	return &buf
}

func TestUntarRejectsEntriesOutsideOfDestination(t *testing.T) {
	for _, name := range []string{"../outside", "dir/../../outside", "/abs/outside"} {
		t.Run(name, func(t *testing.T) {
			err := tar.Untar(t.TempDir(), archive(t, name))
			require.Error(t, err)
		})
	}
}
