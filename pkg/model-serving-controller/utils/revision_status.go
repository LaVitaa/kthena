/*
Copyright The Volcano Authors.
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

package utils

import "strings"

// StatusRevisionName formats an internal revision hash as its ControllerRevision name.
// An empty hash represents an unset status revision.
func StatusRevisionName(msName, hash string) string {
	if hash == "" {
		return ""
	}
	return GenerateControllerRevisionName(msName, hash)
}

// ParseStatusRevision accepts ControllerRevision names and legacy bare hashes.
// Revision hashes use SafeEncodeString and never contain a hyphen.
func ParseStatusRevision(value string) string {
	return value[strings.LastIndexByte(value, '-')+1:]
}
