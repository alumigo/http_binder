/*
 * Copyright 2021 ByteDance Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/bytedance/sonic/ast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const _TwitterJson = `{
  "statuses": [
    {
      "coordinates": null,
      "favorited": false,
      "truncated": false,
      "created_at": "Mon Sep 24 03:35:21 +0000 2012",
      "id_str": "250075927172759552",
      "entities": {
        "urls": [
 
        ],
        "hashtags": [
          {
            "text": "freebandnames",
            "indices": [
              20,
              34
            ]
          }
        ],
        "user_mentions": [
 
        ]
      },
      "in_reply_to_user_id_str": null,
      "contributors": null,
      "text": "Aggressive Ponytail #freebandnames",
      "metadata": {
        "iso_language_code": "en",
        "result_type": "recent"
      },
      "retweet_count": 0,
      "in_reply_to_status_id_str": null,
      "id": 250075927172759552,
      "geo": null,
      "retweeted": false,
      "in_reply_to_user_id": null,
      "place": null,
      "user": {
        "profile_sidebar_fill_color": "DDEEF6",
        "profile_sidebar_border_color": "C0DEED",
        "profile_background_tile": false,
        "name": "Sean Cummings",
        "profile_image_url": "http://a0.twimg.com/profile_images/2359746665/1v6zfgqo8g0d3mk7ii5s_normal.jpeg",
        "created_at": "Mon Apr 26 06:01:55 +0000 2010",
        "location": "LA, CA",
        "follow_request_sent": null,
        "profile_link_color": "0084B4",
        "is_translator": false,
        "id_str": "137238150",
        "entities": {
          "url": {
            "urls": [
              {
                "expanded_url": null,
                "url": "",
                "indices": [
                  0,
                  0
                ]
              }
            ]
          },
          "description": {
            "urls": [
 
            ]
          }
        },
        "default_profile": true,
        "contributors_enabled": false,
        "favourites_count": 0,
        "url": null,
        "profile_image_url_https": "https://si0.twimg.com/profile_images/2359746665/1v6zfgqo8g0d3mk7ii5s_normal.jpeg",
        "utc_offset": -28800,
        "id": 137238150,
        "profile_use_background_image": true,
        "listed_count": 2,
        "profile_text_color": "333333",
        "lang": "en",
        "followers_count": 70,
        "protected": false,
        "notifications": null,
        "profile_background_image_url_https": "https://si0.twimg.com/images/themes/theme1/bg.png",
        "profile_background_color": "C0DEED",
        "verified": false,
        "geo_enabled": true,
        "time_zone": "Pacific Time (US & Canada)",
        "description": "Born 330 Live 310",
        "default_profile_image": false,
        "profile_background_image_url": "http://a0.twimg.com/images/themes/theme1/bg.png",
        "statuses_count": 579,
        "friends_count": 110,
        "following": null,
        "show_all_inline_media": false,
        "screen_name": "sean_cummings"
      },
      "in_reply_to_screen_name": null,
      "source": "<a href=\"//itunes.apple.com/us/app/twitter/id409789998?mt=12%5C%22\" rel=\"\\\"nofollow\\\"\">Twitter for Mac</a>",
      "in_reply_to_status_id": null
    },
    {
      "coordinates": null,
      "favorited": false,
      "truncated": false,
      "created_at": "Fri Sep 21 23:40:54 +0000 2012",
      "id_str": "249292149810667520",
      "entities": {
        "urls": [
 
        ],
        "hashtags": [
          {
            "text": "FreeBandNames",
            "indices": [
              20,
              34
            ]
          }
        ],
        "user_mentions": [
 
        ]
      },
      "in_reply_to_user_id_str": null,
      "contributors": null,
      "text": "Thee Namaste Nerdz. #FreeBandNames",
      "metadata": {
        "iso_language_code": "pl",
        "result_type": "recent"
      },
      "retweet_count": 0,
      "in_reply_to_status_id_str": null,
      "id": 249292149810667520,
      "geo": null,
      "retweeted": false,
      "in_reply_to_user_id": null,
      "place": null,
      "user": {
        "profile_sidebar_fill_color": "DDFFCC",
        "profile_sidebar_border_color": "BDDCAD",
        "profile_background_tile": true,
        "name": "Chaz Martenstein",
        "profile_image_url": "http://a0.twimg.com/profile_images/447958234/Lichtenstein_normal.jpg",
        "created_at": "Tue Apr 07 19:05:07 +0000 2009",
        "location": "Durham, NC",
        "follow_request_sent": null,
        "profile_link_color": "0084B4",
        "is_translator": false,
        "id_str": "29516238",
        "entities": {
          "url": {
            "urls": [
              {
                "expanded_url": null,
                "url": "http://bullcityrecords.com/wnng/",
                "indices": [
                  0,
                  32
                ]
              }
            ]
          },
          "description": {
            "urls": [
 
            ]
          }
        },
        "default_profile": false,
        "contributors_enabled": false,
        "favourites_count": 8,
        "url": "http://bullcityrecords.com/wnng/",
        "profile_image_url_https": "https://si0.twimg.com/profile_images/447958234/Lichtenstein_normal.jpg",
        "utc_offset": -18000,
        "id": 29516238,
        "profile_use_background_image": true,
        "listed_count": 118,
        "profile_text_color": "333333",
        "lang": "en",
        "followers_count": 2052,
        "protected": false,
        "notifications": null,
        "profile_background_image_url_https": "https://si0.twimg.com/profile_background_images/9423277/background_tile.bmp",
        "profile_background_color": "9AE4E8",
        "verified": false,
        "geo_enabled": false,
        "time_zone": "Eastern Time (US & Canada)",
        "description": "You will come to Durham, North Carolina. I will sell you some records then, here in Durham, North Carolina. Fun will happen.",
        "default_profile_image": false,
        "profile_background_image_url": "http://a0.twimg.com/profile_background_images/9423277/background_tile.bmp",
        "statuses_count": 7579,
        "friends_count": 348,
        "following": null,
        "show_all_inline_media": true,
        "screen_name": "bullcityrecords"
      },
      "in_reply_to_screen_name": null,
      "source": "web",
      "in_reply_to_status_id": null
    },
    {
      "coordinates": null,
      "favorited": false,
      "truncated": false,
      "created_at": "Fri Sep 21 23:30:20 +0000 2012",
      "id_str": "249289491129438208",
      "entities": {
        "urls": [
 
        ],
        "hashtags": [
          {
            "text": "freebandnames",
            "indices": [
              29,
              43
            ]
          }
        ],
        "user_mentions": [
 
        ]
      },
      "in_reply_to_user_id_str": null,
      "contributors": null,
      "text": "Mexican Heaven, Mexican Hell #freebandnames",
      "metadata": {
        "iso_language_code": "en",
        "result_type": "recent"
      },
      "retweet_count": 0,
      "in_reply_to_status_id_str": null,
      "id": 249289491129438208,
      "geo": null,
      "retweeted": false,
      "in_reply_to_user_id": null,
      "place": null,
      "user": {
        "profile_sidebar_fill_color": "99CC33",
        "profile_sidebar_border_color": "829D5E",
        "profile_background_tile": false,
        "name": "Thomas John Wakeman",
        "profile_image_url": "http://a0.twimg.com/profile_images/2219333930/Froggystyle_normal.png",
        "created_at": "Tue Sep 01 21:21:35 +0000 2009",
        "location": "Kingston New York",
        "follow_request_sent": null,
        "profile_link_color": "D02B55",
        "is_translator": false,
        "id_str": "70789458",
        "entities": {
          "url": {
            "urls": [
              {
                "expanded_url": null,
                "url": "",
                "indices": [
                  0,
                  0
                ]
              }
            ]
          },
          "description": {
            "urls": [
 
            ]
          }
        },
        "default_profile": false,
        "contributors_enabled": false,
        "favourites_count": 19,
        "url": null,
        "profile_image_url_https": "https://si0.twimg.com/profile_images/2219333930/Froggystyle_normal.png",
        "utc_offset": -18000,
        "id": 70789458,
        "profile_use_background_image": true,
        "listed_count": 1,
        "profile_text_color": "3E4415",
        "lang": "en",
        "followers_count": 63,
        "protected": false,
        "notifications": null,
        "profile_background_image_url_https": "https://si0.twimg.com/images/themes/theme5/bg.gif",
        "profile_background_color": "352726",
        "verified": false,
        "geo_enabled": false,
        "time_zone": "Eastern Time (US & Canada)",
        "description": "Science Fiction Writer, sort of. Likes Superheroes, Mole People, Alt. Timelines.",
        "default_profile_image": false,
        "profile_background_image_url": "http://a0.twimg.com/images/themes/theme5/bg.gif",
        "statuses_count": 1048,
        "friends_count": 63,
        "following": null,
        "show_all_inline_media": false,
        "screen_name": "MonkiesFist"
      },
      "in_reply_to_screen_name": null,
      "source": "web",
      "in_reply_to_status_id": null
    },
    {
      "coordinates": null,
      "favorited": false,
      "truncated": false,
      "created_at": "Fri Sep 21 22:51:18 +0000 2012",
      "id_str": "249279667666817024",
      "entities": {
        "urls": [
 
        ],
        "hashtags": [
          {
            "text": "freebandnames",
            "indices": [
              20,
              34
            ]
          }
        ],
        "user_mentions": [
 
        ]
      },
      "in_reply_to_user_id_str": null,
      "contributors": null,
      "text": "The Foolish Mortals #freebandnames",
      "metadata": {
        "iso_language_code": "en",
        "result_type": "recent"
      },
      "retweet_count": 0,
      "in_reply_to_status_id_str": null,
      "id": 249279667666817024,
      "geo": null,
      "retweeted": false,
      "in_reply_to_user_id": null,
      "place": null,
      "user": {
        "profile_sidebar_fill_color": "BFAC83",
        "profile_sidebar_border_color": "615A44",
        "profile_background_tile": true,
        "name": "Marty Elmer",
        "profile_image_url": "http://a0.twimg.com/profile_images/1629790393/shrinker_2000_trans_normal.png",
        "created_at": "Mon May 04 00:05:00 +0000 2009",
        "location": "Wisconsin, USA",
        "follow_request_sent": null,
        "profile_link_color": "3B2A26",
        "is_translator": false,
        "id_str": "37539828",
        "entities": {
          "url": {
            "urls": [
              {
                "expanded_url": null,
                "url": "http://www.omnitarian.me",
                "indices": [
                  0,
                  24
                ]
              }
            ]
          },
          "description": {
            "urls": [
 
            ]
          }
        },
        "default_profile": false,
        "contributors_enabled": false,
        "favourites_count": 647,
        "url": "http://www.omnitarian.me",
        "profile_image_url_https": "https://si0.twimg.com/profile_images/1629790393/shrinker_2000_trans_normal.png",
        "utc_offset": -21600,
        "id": 37539828,
        "profile_use_background_image": true,
        "listed_count": 52,
        "profile_text_color": "000000",
        "lang": "en",
        "followers_count": 608,
        "protected": false,
        "notifications": null,
        "profile_background_image_url_https": "https://si0.twimg.com/profile_background_images/106455659/rect6056-9.png",
        "profile_background_color": "EEE3C4",
        "verified": false,
        "geo_enabled": false,
        "time_zone": "Central Time (US & Canada)",
        "description": "Cartoonist, Illustrator, and T-Shirt connoisseur",
        "default_profile_image": false,
        "profile_background_image_url": "http://a0.twimg.com/profile_background_images/106455659/rect6056-9.png",
        "statuses_count": 3575,
        "friends_count": 249,
        "following": null,
        "show_all_inline_media": true,
        "screen_name": "Omnitarian"
      },
      "in_reply_to_screen_name": null,
      "source": "<a href=\"//twitter.com/download/iphone%5C%22\" rel=\"\\\"nofollow\\\"\">Twitter for iPhone</a>",
      "in_reply_to_status_id": null
    }
  ],
  "search_metadata": {
    "max_id": 250126199840518145,
    "since_id": 24012619984051000,
    "refresh_url": "?since_id=250126199840518145&q=%23freebandnames&result_type=mixed&include_entities=1",
    "next_results": "?max_id=249279667666817023&q=%23freebandnames&count=4&include_entities=1&result_type=mixed",
    "count": 4,
    "completed_in": 0.035,
    "since_id_str": "24012619984051000",
    "query": "%23freebandnames",
    "max_id_str": "250126199840518145"
  }
}`

var visitorTestCases = []struct {
	name    string
	jsonStr string
}{
	{"default", _TwitterJson},
	{"issue_case01", "[1193.6419677734375]"},
	{"issue653", `{"v0": 0, "m0": {}, "v1": 1, "a0": [], "v2": 2}`},
}

type visitorNodeDiffTest struct {
	t   *testing.T
	str string

	tracer io.Writer

	cursor ast.Node
	stk    visitorNodeStack
	sp     uint8
}

type visitorNodeStack = [256]struct {
	Node   ast.Node
	Object map[string]ast.Node
	Array  []ast.Node

	ObjectKey string
}

func (self *visitorNodeDiffTest) incrSP() {
	self.t.Helper()
	self.sp++
	require.NotZero(self.t, self.sp, "stack overflow")
}

func (self *visitorNodeDiffTest) debugStack() string {
	var buf strings.Builder
	buf.WriteString("[")
	for i := uint8(0); i < self.sp; i++ {
		if i != 0 {
			buf.WriteString(", ")
		}
		if self.stk[i].Array != nil {
			buf.WriteString("Array")
		} else if self.stk[i].Object != nil {
			buf.WriteString("Object")
		} else {
			fmt.Fprintf(&buf, "GetKey(%q)", self.stk[i].ObjectKey)
		}
	}
	buf.WriteString("]")
	return buf.String()
}

func (self *visitorNodeDiffTest) requireType(got int) {
	self.t.Helper()
	want := self.cursor.Type()
	require.EqualValues(self.t, want, got)
}

func (self *visitorNodeDiffTest) toArrayIndex(array ast.Node, i int) {
	// set cursor to next Value if existed
	self.t.Helper()
	n, err := array.Len()
	require.NoError(self.t, err)
	if i < n {
		self.cursor = *array.Index(i)
		require.NoError(self.t, self.cursor.Check())
	}
}

func (self *visitorNodeDiffTest) onValueEnd() {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnValueEnd: %s\n", self.debugStack())
	}
	// cursor should point to the Value now
	self.t.Helper()
	if self.sp == 0 {
		if self.tracer != nil {
			fmt.Fprintf(self.tracer, "EOF\n\n")
		}
		return
	}
	// [..., Array, sp]
	if array := self.stk[self.sp-1].Array; array != nil {
		array = append(array, self.cursor)
		self.stk[self.sp-1].Array = array
		self.toArrayIndex(self.stk[self.sp-1].Node, len(array))
		return
	}
	// [..., Object, ObjectKey, sp]
	require.GreaterOrEqual(self.t, self.sp, uint8(2))
	require.NotNil(self.t, self.stk[self.sp-2].Object)
	require.Nil(self.t, self.stk[self.sp-1].Object)
	require.Nil(self.t, self.stk[self.sp-1].Array)
	self.stk[self.sp-2].Object[self.stk[self.sp-1].ObjectKey] = self.cursor
	self.cursor = self.stk[self.sp-2].Node // reset cursor to Object
	self.sp--                              // pop ObjectKey
}

func (self *visitorNodeDiffTest) OnNull() error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnNull\n")
	}
	self.requireType(ast.V_NULL)
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnBool(v bool) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnBool: %t\n", v)
	}
	if v {
		self.requireType(ast.V_TRUE)
	} else {
		self.requireType(ast.V_FALSE)
	}
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnString(v string) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnString: %q\n", v)
	}
	self.requireType(ast.V_STRING)
	want, err := self.cursor.StrictString()
	require.NoError(self.t, err)
	require.EqualValues(self.t, want, v)
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnInt64(v int64, n json.Number) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnInt64: %d (%q)\n", v, n)
	}
	self.requireType(ast.V_NUMBER)
	want, err := self.cursor.StrictInt64()
	require.NoError(self.t, err)
	require.EqualValues(self.t, want, v)
	nv, err := n.Int64()
	require.NoError(self.t, err)
	require.EqualValues(self.t, want, nv)
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnFloat64(v float64, n json.Number) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnFloat64: %f (%q)\n", v, n)
	}
	self.requireType(ast.V_NUMBER)
	want, err := self.cursor.StrictFloat64()
	require.NoError(self.t, err)
	require.EqualValues(self.t, want, v)
	nv, err := n.Float64()
	require.NoError(self.t, err)
	require.EqualValues(self.t, want, nv)
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnObjectBegin(capacity int) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnObjectBegin: %d\n", capacity)
	}
	self.requireType(ast.V_OBJECT)
	self.stk[self.sp].Node = self.cursor
	self.stk[self.sp].Object = make(map[string]ast.Node, capacity)
	self.incrSP()
	return nil
}

func (self *visitorNodeDiffTest) OnObjectKey(key string) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnObjectKey: %q %s\n", key, self.debugStack())
	}
	require.NotNil(self.t, self.stk[self.sp-1].Object)
	node := self.stk[self.sp-1].Node
	self.stk[self.sp].ObjectKey = key
	self.incrSP()
	self.cursor = *node.Get(key) // set cursor to Value
	require.NoError(self.t, self.cursor.Check())
	return nil
}

func (self *visitorNodeDiffTest) OnObjectEnd() error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnObjectEnd\n")
	}
	object := self.stk[self.sp-1].Object
	require.NotNil(self.t, object)

	node := self.stk[self.sp-1].Node
	pairs, err := node.MapUseNode()
	require.NoError(self.t, err)

	keysGot := make([]string, 0, len(object))
	for key := range object {
		keysGot = append(keysGot, key)
	}
	keysWant := make([]string, 0, len(pairs))
	for key := range pairs {
		keysWant = append(keysWant, key)
	}
	sort.Strings(keysGot)
	sort.Strings(keysWant)
	require.EqualValues(self.t, keysWant, keysGot)

	for key, pair := range pairs {
		typeGot := object[key].Type()
		typeWant := pair.Type()
		require.EqualValues(self.t, typeWant, typeGot)
	}

	// pop Object
	self.sp--
	self.stk[self.sp].Node = ast.Node{}
	self.stk[self.sp].Object = nil

	self.cursor = node // set cursor to this Object
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) OnArrayBegin(capacity int) error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnArrayBegin: %d\n", capacity)
	}
	self.requireType(ast.V_ARRAY)
	self.stk[self.sp].Node = self.cursor
	self.stk[self.sp].Array = make([]ast.Node, 0, capacity)
	self.incrSP()
	self.toArrayIndex(self.stk[self.sp-1].Node, 0)
	return nil
}

func (self *visitorNodeDiffTest) OnArrayEnd() error {
	if self.tracer != nil {
		fmt.Fprintf(self.tracer, "OnArrayEnd\n")
	}
	array := self.stk[self.sp-1].Array
	require.NotNil(self.t, array)

	node := self.stk[self.sp-1].Node
	values, err := node.ArrayUseNode()
	require.NoError(self.t, err)

	require.EqualValues(self.t, len(values), len(array))

	for i, n := 0, len(values); i < n; i++ {
		typeGot := array[i].Type()
		typeWant := values[i].Type()
		require.EqualValues(self.t, typeWant, typeGot)
	}

	// pop Array
	self.sp--
	self.stk[self.sp].Node = ast.Node{}
	self.stk[self.sp].Array = nil

	self.cursor = node // set cursor to this Array
	self.onValueEnd()
	return nil
}

func (self *visitorNodeDiffTest) Run(t *testing.T, str string,
	tracer io.Writer) {
	self.t = t
	self.str = str
	self.tracer = tracer

	self.t.Helper()

	self.cursor = ast.NewRaw(self.str)
	require.NoError(self.t, self.cursor.LoadAll())

	self.stk = visitorNodeStack{}
	self.sp = 0

	require.NoError(self.t, ast.Preorder(self.str, self, nil))
}

func TestVisitor_NodeDiff(t *testing.T) {
	var suite visitorNodeDiffTest

	newTracer := func(t *testing.T) io.Writer {
		const EnableTracer = false
		if !EnableTracer {
			return nil
		}
		basename := strings.ReplaceAll(t.Name(), "/", "_")
		fp, err := os.Create(fmt.Sprintf("../output/%s.log", basename))
		require.NoError(t, err)
		writer := bufio.NewWriter(fp)
		t.Cleanup(func() {
			_ = writer.Flush()
			_ = fp.Close()
		})
		return writer
	}

	for _, c := range visitorTestCases {
		t.Run(c.name, func(t *testing.T) {
			suite.Run(t, c.jsonStr, newTracer(t))
		})
	}
}

type visitorUserNode interface {
	UserNode()
}

type (
	visitorUserNull    struct{}
	visitorUserBool    struct{ Value bool }
	visitorUserInt64   struct{ Value int64 }
	visitorUserFloat64 struct{ Value float64 }
	visitorUserString  struct{ Value string }
	visitorUserObject  struct{ Value map[string]visitorUserNode }
	visitorUserArray   struct{ Value []visitorUserNode }
)

func (*visitorUserNull) UserNode()    {}
func (*visitorUserBool) UserNode()    {}
func (*visitorUserInt64) UserNode()   {}
func (*visitorUserFloat64) UserNode() {}
func (*visitorUserString) UserNode()  {}
func (*visitorUserObject) UserNode()  {}
func (*visitorUserArray) UserNode()   {}

func compareUserNode(tb testing.TB, lhs, rhs visitorUserNode) bool {
	switch lhs := lhs.(type) {
	case *visitorUserNull:
		_, ok := rhs.(*visitorUserNull)
		return assert.True(tb, ok)
	case *visitorUserBool:
		rhs, ok := rhs.(*visitorUserBool)
		return assert.True(tb, ok) && assert.Equal(tb, lhs.Value, rhs.Value)
	case *visitorUserInt64:
		rhs, ok := rhs.(*visitorUserInt64)
		return assert.True(tb, ok) && assert.Equal(tb, lhs.Value, rhs.Value)
	case *visitorUserFloat64:
		rhs, ok := rhs.(*visitorUserFloat64)
		return assert.True(tb, ok) && assert.Equal(tb, lhs.Value, rhs.Value)
	case *visitorUserString:
		rhs, ok := rhs.(*visitorUserString)
		return assert.True(tb, ok) && assert.Equal(tb, lhs.Value, rhs.Value)
	case *visitorUserObject:
		rhs, ok := rhs.(*visitorUserObject)
		if !(assert.True(tb, ok) && assert.Equal(tb, len(lhs.Value), len(rhs.Value))) {
			return false
		}
		for key, lhs := range lhs.Value {
			rhs, ok := rhs.Value[key]
			if !(assert.True(tb, ok) && assert.True(tb, compareUserNode(tb, lhs, rhs))) {
				return false
			}
		}
		return true
	case *visitorUserArray:
		rhs, ok := rhs.(*visitorUserArray)
		if !(assert.True(tb, ok) && assert.Equal(tb, len(lhs.Value), len(rhs.Value))) {
			return false
		}
		for i, n := 0, len(lhs.Value); i < n; i++ {
			if !assert.True(tb, compareUserNode(tb, lhs.Value[i], rhs.Value[i])) {
				return false
			}
		}
		return true
	default:
		tb.Fatalf("unexpected type of UserNode: %T", lhs)
		return false
	}
}

type visitorUserNodeDecoder interface {
	Reset()
	Decode(str string) (visitorUserNode, error)
}

var _ visitorUserNodeDecoder = (*visitorUserNodeASTDecoder)(nil)

type visitorUserNodeASTDecoder struct{}

func (self *visitorUserNodeASTDecoder) Reset() {}

func (self *visitorUserNodeASTDecoder) Decode(str string) (visitorUserNode, error) {
	root := ast.NewRaw(str)
	if err := root.LoadAll(); err != nil {
		return nil, err
	}
	return self.decodeValue(&root)
}

func (self *visitorUserNodeASTDecoder) decodeValue(root *ast.Node) (visitorUserNode, error) {
	switch typ := root.Type(); typ {
	// embed (*Node).Check
	case ast.V_NONE:
		return nil, ast.ErrNotExist
	case ast.V_ERROR:
		return nil, root

	case ast.V_NULL:
		return &visitorUserNull{}, nil
	case ast.V_TRUE:
		return &visitorUserBool{Value: true}, nil
	case ast.V_FALSE:
		return &visitorUserBool{Value: false}, nil

	case ast.V_STRING:
		value, err := root.StrictString()
		if err != nil {
			return nil, err
		}
		return &visitorUserString{Value: value}, nil

	case ast.V_NUMBER:
		value, err := root.StrictNumber()
		if err != nil {
			return nil, err
		}
		i64, ierr := value.Int64()
		if ierr == nil {
			return &visitorUserInt64{Value: i64}, nil
		}
		f64, ferr := value.Float64()
		if ferr == nil {
			return &visitorUserFloat64{Value: f64}, nil
		}
		return nil, fmt.Errorf("invalid number: %v, ierr: %v, ferr: %v",
			value, ierr, ferr)

	case ast.V_ARRAY:
		nodes, err := root.ArrayUseNode()
		if err != nil {
			return nil, err
		}
		values := make([]visitorUserNode, len(nodes))
		for i := 0; i < len(nodes); i++ {
			n := &nodes[i]
			value, err := self.decodeValue(n)
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
		return &visitorUserArray{Value: values}, nil

	case ast.V_OBJECT:
		pairs, err := root.MapUseNode()
		if err != nil {
			return nil, err
		}
		values := make(map[string]visitorUserNode, len(pairs))
		for k, v := range pairs {
			value, err := self.decodeValue(&v)
			if err != nil {
				return nil, err
			}
			values[k] = value
		}
		return &visitorUserObject{Value: values}, nil

	case ast.V_ANY:
		fallthrough
	default:
		return nil, fmt.Errorf("unexpected Node type: %v", typ)
	}
}

var _ visitorUserNodeDecoder = (*visitorUserNodeVisitorDecoder)(nil)

type visitorUserNodeVisitorDecoder struct {
	stk visitorUserNodeStack
	sp  uint8
}

type visitorUserNodeStack = [256]struct {
	val visitorUserNode
	obj map[string]visitorUserNode
	arr []visitorUserNode
	key string
}

func (self *visitorUserNodeVisitorDecoder) Reset() {
	self.stk = visitorUserNodeStack{}
	self.sp = 0
}

func (self *visitorUserNodeVisitorDecoder) Decode(str string) (visitorUserNode, error) {
	if err := ast.Preorder(str, self, nil); err != nil {
		return nil, err
	}
	return self.result()
}

func (self *visitorUserNodeVisitorDecoder) result() (visitorUserNode, error) {
	if self.sp != 1 {
		return nil, fmt.Errorf("incorrect sp: %d", self.sp)
	}
	return self.stk[0].val, nil
}

func (self *visitorUserNodeVisitorDecoder) incrSP() error {
	self.sp++
	if self.sp == 0 {
		return fmt.Errorf("reached max depth: %d", len(self.stk))
	}
	return nil
}

func (self *visitorUserNodeVisitorDecoder) OnNull() error {
	self.stk[self.sp].val = &visitorUserNull{}
	if err := self.incrSP(); err != nil {
		return err
	}
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnBool(v bool) error {
	self.stk[self.sp].val = &visitorUserBool{Value: v}
	if err := self.incrSP(); err != nil {
		return err
	}
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnString(v string) error {
	self.stk[self.sp].val = &visitorUserString{Value: v}
	if err := self.incrSP(); err != nil {
		return err
	}
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnInt64(v int64, n json.Number) error {
	self.stk[self.sp].val = &visitorUserInt64{Value: v}
	if err := self.incrSP(); err != nil {
		return err
	}
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnFloat64(v float64, n json.Number) error {
	self.stk[self.sp].val = &visitorUserFloat64{Value: v}
	if err := self.incrSP(); err != nil {
		return err
	}
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnObjectBegin(capacity int) error {
	self.stk[self.sp].obj = make(map[string]visitorUserNode, capacity)
	return self.incrSP()
}

func (self *visitorUserNodeVisitorDecoder) OnObjectKey(key string) error {
	self.stk[self.sp].key = key
	return self.incrSP()
}

func (self *visitorUserNodeVisitorDecoder) OnObjectEnd() error {
	self.stk[self.sp-1].val = &visitorUserObject{Value: self.stk[self.sp-1].obj}
	self.stk[self.sp-1].obj = nil
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) OnArrayBegin(capacity int) error {
	self.stk[self.sp].arr = make([]visitorUserNode, 0, capacity)
	return self.incrSP()
}

func (self *visitorUserNodeVisitorDecoder) OnArrayEnd() error {
	self.stk[self.sp-1].val = &visitorUserArray{Value: self.stk[self.sp-1].arr}
	self.stk[self.sp-1].arr = nil
	return self.onValueEnd()
}

func (self *visitorUserNodeVisitorDecoder) onValueEnd() error {
	if self.sp == 1 {
		return nil
	}
	// [..., Array, Value, sp]
	if self.stk[self.sp-2].arr != nil {
		self.stk[self.sp-2].arr = append(self.stk[self.sp-2].arr, self.stk[self.sp-1].val)
		self.sp--
		return nil
	}
	// [..., Object, ObjectKey, Value, sp]
	self.stk[self.sp-3].obj[self.stk[self.sp-2].key] = self.stk[self.sp-1].val
	self.sp -= 2
	return nil
}

func testUserNodeDiff(t *testing.T, d1, d2 visitorUserNodeDecoder, str string) {
	t.Helper()
	d1.Reset()
	n1, err := d1.Decode(_TwitterJson)
	require.NoError(t, err)

	d2.Reset()
	n2, err := d2.Decode(_TwitterJson)
	require.NoError(t, err)

	require.True(t, compareUserNode(t, n1, n2))
}

func TestVisitor_UserNodeDiff(t *testing.T) {
	var d1 visitorUserNodeASTDecoder
	var d2 visitorUserNodeVisitorDecoder

	for _, c := range visitorTestCases {
		t.Run(c.name, func(t *testing.T) {
			testUserNodeDiff(t, &d1, &d2, c.jsonStr)
		})
	}
}

type skipVisitor struct {
	sp        int
	Skip      int
	inSkip    bool
	CountSkip int
}

func (self *skipVisitor) OnNull() error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnFloat64(v float64, n json.Number) error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnInt64(v int64, n json.Number) error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnBool(v bool) error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnString(v string) error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnObjectBegin(capacity int) error {
	println("self.sp", self.sp)
	if self.sp == self.Skip {
		self.inSkip = true
		self.CountSkip++
		println("op skip")
		self.sp++
		return ast.VisitOPSkip
	}
	self.sp++
	return nil
}

func (self *skipVisitor) OnObjectKey(key string) error {
	if self.sp == self.Skip+1 && self.inSkip {
		panic("unexpected key")
	}
	return nil
}

func (self *skipVisitor) OnObjectEnd() error {
	if self.sp == self.Skip+1 {
		if !self.inSkip {
			panic("not in skip")
		}
		self.inSkip = false
		println("finish op skip")
	}
	self.sp--
	return nil
}

func (self *skipVisitor) OnArrayBegin(capacity int) error {
	println("arr self.sp", self.sp)
	if self.sp == self.Skip {
		self.inSkip = true
		self.CountSkip++
		println("arr op skip")
		self.sp++
		return ast.VisitOPSkip
	}
	self.sp++
	return nil
}

func (self *skipVisitor) OnArrayEnd() error {
	println("arr self.sp", self.sp)
	if self.sp == self.Skip+1 {
		if !self.inSkip {
			panic("arr not in skip")
		}
		self.inSkip = false
		println("arr finish op skip")
	}
	self.sp--
	return nil
}

func TestVisitor_OpSkip(t *testing.T) {
	var suite skipVisitor
	suite.Skip = 1
	ast.Preorder(`{ "a": [ null ] , "b": 1, "c": { "1" : 1 } }`, &suite, nil)
	if suite.CountSkip != 2 {
		t.Fatal(suite.CountSkip)
	}
}

func BenchmarkVisitor_UserNode(b *testing.B) {
	const str = _TwitterJson
	b.Run("AST", func(b *testing.B) {
		var d visitorUserNodeASTDecoder
		b.ResetTimer()
		for k := 0; k < b.N; k++ {
			d.Reset()
			_, err := d.Decode(str)
			require.NoError(b, err)
			b.SetBytes(int64(len(str)))
		}
	})
	b.Run("Visitor", func(b *testing.B) {
		var d visitorUserNodeVisitorDecoder
		b.ResetTimer()
		for k := 0; k < b.N; k++ {
			d.Reset()
			v, err := d.Decode(str)
			_ = v
			require.NoError(b, err)
			b.SetBytes(int64(len(str)))
		}
	})
}
