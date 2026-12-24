package main

import (
	flagrt "flag-lang/runtime"
	burp "flagbuild/burp"
	csv "flagbuild/csv"
	prologue "flagbuild/prologue"

	"strings"
)

// Source namespace: frs
// Uses the fractions above to make an infinite points list, multiplying the points by the fractions.
func get_scores_list_arity_1(base flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:11:3
		return flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("#() expects exactly 1 arguments")
			}
			__p1 := args[0]
			for {
				_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:11:8
				return flagrt.Mul(__p1, base)
			}
		}), fractions)
	}
}
func get_scores_list_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("get_scores_list expects exactly 1 arguments")
	}
	return get_scores_list_arity_1(args[0])
}

// Parse a gender string to :male, :female, :non-binary, or :none.
//
//	N or any string containing non/binary (case-insensitive) is :non-binary.
//	Anything else that is not male or female is :none. nil stays nil.
func gender_from_string_arity_1(s flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:19:13
		var if_result_8 flagrt.Value
		if flagrt.IsNil(s) {
			if_result_8 = flagrt.NilValue
		} else {
			var let_result_7 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:78:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:78:10
				var text = flagrt.GoBind_packages_StringUpperCase.Fn(flagrt.GoBind_packages_StringReplace.Fn(s, flagStr__, flagStr_))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:21:14
				var ch = flagrt.First(text)
				var let_result_2 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:13
					var or_tmp = flagrt.GoBind_packages_StringIncludes.Fn(text, flagStr_NON)
					var if_result_1 flagrt.Value
					if flagrt.IsTruthy(or_tmp) {
						if_result_1 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:40
						if_result_1 = flagrt.GoBind_packages_StringIncludes.Fn(text, flagStr_BINARY)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
					let_result_2 = if_result_1
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
				var if_result_6 flagrt.Value
				if flagrt.IsTruthy(let_result_2) {
					if_result_6 = flagKw_non_binary
				} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:24:9
					var if_result_5 flagrt.Value
					if flagrt.Eq(ch, flagChar) {
						if_result_5 = flagKw_male
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:25:9
						var if_result_4 flagrt.Value
						if flagrt.Eq(ch, flagChar_1) {
							if_result_4 = flagKw_female
						} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:26:9
							var if_result_3 flagrt.Value
							if flagrt.Eq(ch, flagChar_2) {
								if_result_3 = flagKw_non_binary
							} else {
								if_result_3 = flagKw_none
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
							if_result_4 = if_result_3
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
						if_result_5 = if_result_4
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
					if_result_6 = if_result_5
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
				let_result_7 = if_result_6
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:5
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:16
			if_result_8 = let_result_7
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:3
		return if_result_8
	}
}
func gender_from_string_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("gender_from_string expects exactly 1 arguments")
	}
	return gender_from_string_arity_1(args[0])
}

func safe_parse_int_arity_1(s flagrt.Value) flagrt.Value {
	for {
		var let_result_12 flagrt.Value
		{
			var tmp = s
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:95:12
			var if_result_11 flagrt.Value
			if flagrt.Eq(tmp, flagrt.NilValue) {
				if_result_11 = flagrt.NilValue
			} else {
				var let_result_10 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:97:18
					var tmp = flagrt.GoBind_packages_StringTrim.Fn(tmp)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:95:12
					var if_result_9 flagrt.Value
					if flagrt.Eq(tmp, flagrt.NilValue) {
						if_result_9 = flagrt.NilValue
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:97:18
						if_result_9 = flagrt.GoBind_packages_LongParse.Fn(tmp)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:95:8
					let_result_10 = if_result_9
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:94:6
				if_result_11 = let_result_10
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:95:8
			let_result_12 = if_result_11
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:94:6
		return let_result_12
	}
}
func safe_parse_int_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("safe_parse_int expects exactly 1 arguments")
	}
	return safe_parse_int_arity_1(args[0])
}

// Applies f to each non-blank, non-comment line.
//
//	f receives the trimmed line as string.
func process_lines_arity_2(filepath flagrt.Value, f flagrt.Value) flagrt.Value {
	for {
		var let_result_15 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:38:19
			var rdr = flagrt.GoBind_runtime_OpenFile.Fn(filepath)
			let_result_15 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
				defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 0 {
						panic("fn expects exactly 0 arguments")
					}
					for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
						return prologue.Close_arity_1(rdr)
					}
				}))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:39:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
				return flagrt.DoAll(flagrt.Map(f, flagrt.Map(flagrt.GoBind_packages_StringUpperCase, flagrt.FnRemove(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 1 {
						panic("#() expects exactly 1 arguments")
					}
					__p1 := args[0]
					for {
						_ = __p1
						var let_result_14 flagrt.Value
						{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:41:23
							var or_tmp = flagrt.GoBind_packages_StringBlank.Fn(__p1)
							var if_result_13 flagrt.Value
							if flagrt.IsTruthy(or_tmp) {
								if_result_13 = or_tmp
							} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:41:38
								if_result_13 = flagrt.GoBind_packages_StringStartsWith.Fn(__p1, flagStr___1)
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
							let_result_14 = if_result_13
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
						return let_result_14
					}
				}), flagrt.Map(flagrt.GoBind_packages_StringTrim, flagrt.LineSeq(rdr))))))
			}()
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
		return let_result_15
	}
}
func process_lines_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("process_lines expects exactly 2 arguments")
	}
	return process_lines_arity_2(args[0], args[1])
}

func name_translator_factory_arity_0() flagrt.Value {
	for {
		var let_result_20 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:48:30
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:47:15
			var rules = process_lines_arity_2(flagStr_TowerRunningRaceData_tra, flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				line := args[0]
				for {
					var let_result_16 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:49:53
						var __bind0 = flagrt.GoBind_packages_StringSplit.Fn(line, flagStr___2, flagLong_2)
						var __dseq1 = flagrt.SeqFirst(__bind0)
						var pattern = __dseq1
						var __dseq2 = flagrt.SeqFirst(flagrt.SeqRest(__bind0))
						var name = __dseq2
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:50:35
						let_result_16 = flagrt.NewArray(flagrt.GoBind_runtime_RegexCompile.Fn(pattern), name)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:49:32
					return let_result_16
				}
			}))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:51:5
			let_result_20 = flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				name := args[0]
				for {
					var let_result_19 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:52:17
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:52:11
						var or_tmp = flagrt.Some(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
							if len(args) != 1 {
								panic("fn expects exactly 1 arguments")
							}
							__arg0 := args[0]
							for {
								var __dseq0 = flagrt.SeqFirst(__arg0)
								var re = __dseq0
								var __dseq1 = flagrt.SeqFirst(flagrt.SeqRest(__arg0))
								var repl = __dseq1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:53:25
								var if_result_17 flagrt.Value
								if flagrt.IsTruthy(flagrt.GoBind_runtime_RegexCompile.Fn(re, name)) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:12
									if_result_17 = repl
								} else {
									if_result_17 = flagrt.NilValue
								}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:3
								return if_result_17
							}
						}), rules)
						var if_result_18 flagrt.Value
						if flagrt.IsTruthy(or_tmp) {
							if_result_18 = or_tmp
						} else {
							if_result_18 = name
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
						let_result_19 = if_result_18
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
					return let_result_19
				}
			})
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:47:3
		return let_result_20
	}
}
func name_translator_factory_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("name_translator_factory expects exactly 0 arguments")
	}
	return name_translator_factory_arity_0()
}

// Reads TowerRunningRaceData/foreign.dat and returns a function that
//
//	returns true when an athlete name exactly matches a line in the file.
func foreign_marker_factory_arity_0() flagrt.Value {
	for {
		var let_result_21 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:62:28
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:62:23
			var foreign_names = flagrt.Set(process_lines_arity_2(flagStr_TowerRunningRaceData_for, prologue.Identity))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:63:5
			let_result_21 = flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				name := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:64:7
					return flagrt.NewBool(flagrt.Contains(foreign_names, name))
				}
			})
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:62:3
		return let_result_21
	}
}
func foreign_marker_factory_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("foreign_marker_factory expects exactly 0 arguments")
	}
	return foreign_marker_factory_arity_0()
}

func normalize_athlete_arity_1(athlete flagrt.Value) flagrt.Value {
	for {
		var let_result_29 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:70:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:70:23
			var old_name = flagrt.NotEmpty(flagrt.KeywordGet(athlete, flagKw_name))
			var if_result_28 flagrt.Value
			if flagrt.IsTruthy(old_name) {
				var let_result_27 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:71:20
					var new_name = translate_name.Fn(old_name)
					var let_result_26 flagrt.Value
					{
						var tmp = athlete
						var let_result_25 flagrt.Value
						{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:54:7
							var if_result_22 bool
							if flagrt.Eq(old_name, new_name) {
								if_result_22 = false
							} else {
								if_result_22 = true
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:54:3
							var if_result_23 flagrt.Value
							if if_result_22 {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:124:18
								if_result_23 = flagrt.Assoc(tmp, flagKw_name, new_name)
							} else {
								if_result_23 = tmp
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:123:16
							var tmp = if_result_23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:74:15
							var if_result_24 flagrt.Value
							if flagrt.IsTruthy(foreign_name_q.Fn(new_name)) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:124:18
								if_result_24 = flagrt.Assoc(tmp, flagKw_foreign, flagrt.NewBool(true))
							} else {
								if_result_24 = tmp
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:123:16
							let_result_25 = if_result_24
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:122:6
						let_result_26 = let_result_25
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:122:6
					let_result_27 = let_result_26
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:71:5
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:183:10
				if_result_28 = let_result_27
			} else {
				if_result_28 = flagrt.NilValue
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:182:8
			let_result_29 = if_result_28
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:181:6
		return let_result_29
	}
}
func normalize_athlete_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("normalize_athlete expects exactly 1 arguments")
	}
	return normalize_athlete_arity_1(args[0])
}

// Given an array of strings from the CSV row, make an athlete struct.
func athlete_from_row_arity_1(row flagrt.Value) flagrt.Value {
	for {
		var let_result_30 flagrt.Value
		{
			var __bind0 = row
			var __dseq1 = flagrt.SeqFirst(__bind0)
			var _ = __dseq1
			var __dseq2 = flagrt.SeqFirst(flagrt.SeqRest(__bind0))
			var raw_name = __dseq2
			var __dseq3 = flagrt.SeqFirst(flagrt.SeqRest(flagrt.SeqRest(__bind0)))
			var age_str = __dseq3
			var __dseq4 = flagrt.SeqFirst(flagrt.SeqRest(flagrt.SeqRest(flagrt.SeqRest(__bind0))))
			var sex_str = __dseq4
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:82:31
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:83:31
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:81:5
			let_result_30 = normalize_athlete_arity_1(flagrt.NewMap(flagKw_name, raw_name, flagKw_sex, get_sex_from_string.Fn(sex_str), flagKw_age, safe_parse_int_arity_1(age_str)))
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:80:3
		return let_result_30
	}
}
func athlete_from_row_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("athlete_from_row expects exactly 1 arguments")
	}
	return athlete_from_row_arity_1(args[0])
}

// Get the race name into a struct, with an optional category if there is a dash.
func parse_name_and_category_arity_1(race_description flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:91:25
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:91:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:90:3
		return prologue.Zipmap_arity_2(flagVec, flagrt.Map(flagrt.GoBind_packages_StringTrim, flagrt.GoBind_packages_StringSplit.Fn(race_description, flagStr___3, flagLong_2)))
	}
}
func parse_name_and_category_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("parse_name_and_category expects exactly 1 arguments")
	}
	return parse_name_and_category_arity_1(args[0])
}

// Create a URL string from the filename so users can see the data in GitHub.
func to_url_arity_1(filename flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:97:14
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:97:8
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:96:3
		return flagrt.NewString(flagrt.Str("https://github.com/davidhanley/TowerRunningRaceData/blob/main/", flagrt.Last(flagrt.GoBind_packages_StringSplit.Fn(filename, flagStr___4))))
	}
}
func to_url_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("to_url expects exactly 1 arguments")
	}
	return to_url_arity_1(args[0])
}

// Returns a sequence with only the first item for each key value.
//
//	Preserves input order.
func distinct_by_key_arity_2(keyfn flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
		var let_result_33 flagrt.Value
		{
			var __bind0 = flagSet
			var seen = __bind0
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:104:13
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:104:5
			let_result_33 = flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				item := args[0]
				for {
					var let_result_32 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:105:21
						var k = flagrt.Call(keyfn, item)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:106:25
						var if_result_31 flagrt.Value
						if flagrt.Contains(seen, k) {
							if_result_31 = flagrt.NilValue
						} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:107:17
							_ = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:107:31
								seen = flagrt.Conj(seen, k)
								return seen
							}()
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:16
							if_result_31 = flagrt.NewBool(true)
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:23:3
						let_result_32 = if_result_31
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:105:13
					return let_result_32
				}
			}), coll)
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:103:3
		return let_result_33
	}
}
func distinct_by_key_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("distinct_by_key expects exactly 2 arguments")
	}
	return distinct_by_key_arity_2(args[0], args[1])
}

// Returns a sequence of athletes distinct by name and age.
//
//	Keeps the first occurrence of each name/age pair (preserves original order).
func distinct_athletes_arity_1(athletes flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:114:20
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:114:3
		return distinct_by_key_arity_2(flagrt.FnJuxt(flagKw_name, flagKw_age), athletes)
	}
}
func distinct_athletes_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("distinct_athletes expects exactly 1 arguments")
	}
	return distinct_athletes_arity_1(args[0])
}

// Given a sequence of athletes and the race header, add the header, and the score and rank for each athlete.
func add_scores_and_rank_arity_2(athletes flagrt.Value, header flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:120:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:120:17
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:120:57
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:119:3
		return flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 3 {
				panic("#() expects exactly 3 arguments")
			}
			__p1 := args[0]
			__p2 := args[1]
			__p3 := args[2]
			for {
				_ = __p1
				_ = __p2
				_ = __p3
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:119:66
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:119:8
				return flagrt.Assoc(__p1, flagKw_header, header, flagKw_points_scored, __p2, flagKw_overall_rank, flagrt.Inc(__p3))
			}
		}), athletes, get_scores_list_arity_1(flagrt.KeywordGet(header, flagKw_race_points)), flagrt.Range())
	}
}
func add_scores_and_rank_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("add_scores_and_rank expects exactly 2 arguments")
	}
	return add_scores_and_rank_arity_2(args[0], args[1])
}

// Athletes in finish order for a scored gender field.
func athletes_for_gender_arity_2(athletes flagrt.Value, gender flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:129:7
		var if_result_34 flagrt.Value
		if flagrt.Eq(gender, flagKw_all) {
			if_result_34 = athletes
		} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:131:5
			if_result_34 = flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("#() expects exactly 1 arguments")
				}
				__p1 := args[0]
				for {
					_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:131:24
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:131:13
					return flagrt.NewBool(flagrt.Eq(gender, flagrt.KeywordGet(__p1, flagKw_sex)))
				}
			}), athletes)
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:129:3
		return if_result_34
	}
}
func athletes_for_gender_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("athletes_for_gender expects exactly 2 arguments")
	}
	return athletes_for_gender_arity_2(args[0], args[1])
}

// Keep athletes distinct by name and age, separate by gender, and keep race results unscored.
//
//	:all is the mixed field (every gender, original finish order).
func distinct_separate_arity_2(header flagrt.Value, athletes flagrt.Value) flagrt.Value {
	for {
		var let_result_35 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:137:20
			var distincted = distinct_athletes_arity_1(athletes)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:139:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:140:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:141:18
			let_result_35 = flagrt.NewMap(flagKw_header, header, flagKw_male, athletes_for_gender_arity_2(distincted, flagKw_male), flagKw_female, athletes_for_gender_arity_2(distincted, flagKw_female), flagKw_non_binary, athletes_for_gender_arity_2(distincted, flagKw_non_binary), flagKw_all, distincted)
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:137:3
		return let_result_35
	}
}
func distinct_separate_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("distinct_separate expects exactly 2 arguments")
	}
	return distinct_separate_arity_2(args[0], args[1])
}

// Given a sequence of strings, parse a race from that. The structure of a race is all the athletes who competed.
//
//	As we operate on athletes, each athlete has a copy of the race info, points, date, name, etc.
func get_race_from_csv_strings_arity_3(sheet_strings flagrt.Value, date_filter flagrt.Value, filename flagrt.Value) flagrt.Value {
	for {
		var let_result_41 flagrt.Value
		{
			var __bind0 = sheet_strings
			var __dseq1 = flagrt.SeqFirst(__bind0)
			var namestr = __dseq1
			var __dseq2 = flagrt.SeqFirst(flagrt.SeqRest(__bind0))
			var datestr = __dseq2
			var __dseq3 = flagrt.SeqFirst(flagrt.SeqRest(flagrt.SeqRest(__bind0)))
			var _ = __dseq3
			var __dseq4 = flagrt.SeqFirst(flagrt.SeqRest(flagrt.SeqRest(flagrt.SeqRest(__bind0))))
			var pointsstr = __dseq4
			var rest = flagrt.SeqRest(flagrt.SeqRest(flagrt.SeqRest(flagrt.SeqRest(__bind0))))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:149:26
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:149:14
			var date = parse_date.Fn(flagrt.First(datestr))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:150:32
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:150:16
			var points = safe_parse_int_arity_1(flagrt.First(pointsstr))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:151:47
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:151:22
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:151:101
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:151:16
			var header = flagrt.Conj(parse_name_and_category_arity_1(flagrt.First(namestr)), flagrt.NewMap(flagKw_date, date, flagKw_race_points, points, flagKw_url, to_url_arity_1(filename)))
			var let_result_39 flagrt.Value
			{
				var and_tmp = points
				var if_result_38 flagrt.Value
				if flagrt.IsTruthy(and_tmp) {
					var let_result_37 flagrt.Value
					{
						var and_tmp = date
						var if_result_36 flagrt.Value
						if flagrt.IsTruthy(and_tmp) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:152:28
							if_result_36 = flagrt.Call(date_filter, date)
						} else {
							if_result_36 = and_tmp
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:42:8
						let_result_37 = if_result_36
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:41:6
					if_result_38 = let_result_37
				} else {
					if_result_38 = and_tmp
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:45:8
				let_result_39 = if_result_38
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:44:6
			var if_result_40 flagrt.Value
			if flagrt.IsTruthy(let_result_39) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:153:33
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:153:7
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:12
				if_result_40 = distinct_separate_arity_2(header, flagrt.FnKeep(athlete_from_row, rest))
			} else {
				if_result_40 = flagrt.NilValue
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:3
			let_result_41 = if_result_40
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:148:3
		return let_result_41
	}
}
func get_race_from_csv_strings_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 3 {
		panic("get_race_from_csv_strings expects exactly 3 arguments")
	}
	return get_race_from_csv_strings_arity_3(args[0], args[1], args[2])
}

func clean_line_arity_1(line flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:156:25
		return flagrt.Map(trim_and_upper, line)
	}
}
func clean_line_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("clean_line expects exactly 1 arguments")
	}
	return clean_line_arity_1(args[0])
}

// Read a CSV into a sequence, clean the lines, and feed that to a supplied function.
//
//	Use doall to make sure all processing happens before the file is closed.
func read_csv_file_into_arity_2(filename flagrt.Value, pfunc flagrt.Value) flagrt.Value {
	for {
		var let_result_42 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:162:19
			var rdr = flagrt.GoBind_runtime_OpenFile.Fn(filename)
			let_result_42 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
				defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 0 {
						panic("fn expects exactly 0 arguments")
					}
					for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
						return prologue.Close_arity_1(rdr)
					}
				}))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:163:35
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:163:19
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:163:12
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:163:5
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
				return flagrt.DoAll(flagrt.Call(pfunc, flagrt.Map(clean_line, csv.Read_csv.Fn(rdr, flagMap))))
			}()
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
		return let_result_42
	}
}
func read_csv_file_into_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("read_csv_file_into expects exactly 2 arguments")
	}
	return read_csv_file_into_arity_2(args[0], args[1])
}

// Look for all the race data files, returning a list of them.
func scan_directories_arity_0() flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:171:12
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:169:4
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
		return flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("fn expects exactly 1 arguments")
			}
			filename := args[0]
			for {
				var let_result_44 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:171:31
					var or_tmp = flagrt.GoBind_packages_StringEndsWith.Fn(filename, flagStr__csv)
					var if_result_43 flagrt.Value
					if flagrt.IsTruthy(or_tmp) {
						if_result_43 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:171:64
						if_result_43 = flagrt.GoBind_packages_StringEndsWith.Fn(filename, flagStr__json)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
					let_result_44 = if_result_43
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
				return let_result_44
			}
		}), flagrt.Map(flagKw_filename, flagrt.GoBind_runtime_ScanDirectory.Fn(flagStr_TowerRunningRaceData)))
	}
}
func scan_directories_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("scan_directories expects exactly 0 arguments")
	}
	return scan_directories_arity_0()
}

// Map the race-to-strings function over the contents of the race file.
func read_csv_race_arity_2(filename flagrt.Value, keep_race_q flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:176:3
		return read_csv_file_into_arity_2(filename, flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("#() expects exactly 1 arguments")
			}
			__p1 := args[0]
			for {
				_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:176:32
				return get_race_from_csv_strings_arity_3(__p1, keep_race_q, filename)
			}
		}))
	}
}
func read_csv_race_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("read_csv_race expects exactly 2 arguments")
	}
	return read_csv_race_arity_2(args[0], args[1])
}

// Like partition-by but decides split based on consecutive pairs.
func partition_when_arity_2(should_continue_q flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:181:7
		var if_result_48 flagrt.Value
		if flagrt.IsTruthy(prologue.Not_empty_q_arity_1(coll)) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:183:6
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:188:8
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:189:6
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:182:5
			if_result_48 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 2 {
					panic("fn expects exactly 2 arguments")
				}
				acc := args[0]
				x := args[1]
				for {
					var let_result_46 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:184:16
						var or_tmp = flagrt.IsEmpty(acc)
						var if_result_45 flagrt.Value
						if or_tmp {
							if_result_45 = flagrt.NewBool(or_tmp)
						} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:185:40
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:185:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:185:16
							if_result_45 = flagrt.Call(should_continue_q, flagrt.Last(flagrt.Last(acc)), x)
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
						let_result_46 = if_result_45
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
					var if_result_47 flagrt.Value
					if flagrt.IsTruthy(let_result_46) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:186:27
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:186:22
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:186:10
						if_result_47 = prologue.Update_variadic(acc, flagrt.Dec(flagrt.NewLong(int64(flagrt.Count(acc)))), flagrt.NewFunction(flagrt.FnConj), x)
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:187:10
						if_result_47 = flagrt.Conj(acc, flagrt.NewArray(x))
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:184:8
					return if_result_47
				}
			}), flagrt.NewArray(flagrt.NewArray(flagrt.First(coll))), flagrt.Next(coll))
		} else {
			if_result_48 = flagVec_2
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:181:3
		return if_result_48
	}
}
func partition_when_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("partition_when expects exactly 2 arguments")
	}
	return partition_when_arity_2(args[0], args[1])
}

// See if two athletes might be the same person based on age.
func ages_compatible_q_arity_2(athlete1 flagrt.Value, athlete2 flagrt.Value) flagrt.Value {
	for {
		var let_result_53 bool
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:195:14
			var age1 = flagrt.KeywordGet(athlete1, flagKw_age)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:196:14
			var age2 = flagrt.KeywordGet(athlete2, flagKw_age)
			var let_result_52 bool
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:197:9
				var or_tmp = flagrt.IsNil(age1)
				var if_result_51 bool
				if or_tmp {
					if_result_51 = or_tmp
				} else {
					var let_result_50 bool
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:198:9
						var or_tmp = flagrt.IsNil(age2)
						var if_result_49 bool
						if or_tmp {
							if_result_49 = or_tmp
						} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:199:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:199:13
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:199:9
							if_result_49 = flagrt.Le(flagrt.GoBind_runtime_Abs.Fn(flagrt.Sub(age1, age2)), flagLong_1)
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
						let_result_50 = if_result_49
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
					if_result_51 = let_result_50
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:34:8
				let_result_52 = if_result_51
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:33:6
			let_result_53 = let_result_52
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:195:3
		return flagrt.NewBool(let_result_53)
	}
}
func ages_compatible_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("ages_compatible_q expects exactly 2 arguments")
	}
	return ages_compatible_q_arity_2(args[0], args[1])
}

// If two athletes share a name but have very different ages, treat them as different athletes.
//
//	This is very rare, so the cost of partitioning is only paid when needed.
func partition_athlete_arity_1(ath_list flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:205:36
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:205:3
		return partition_when_arity_2(ages_compatible_q, flagrt.SortBy(flagKw_age, ath_list))
	}
}
func partition_athlete_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("partition_athlete expects exactly 1 arguments")
	}
	return partition_athlete_arity_1(args[0])
}

// Create the result row struct: name, sex, age, total points, and events.
func create_athlete_row_arity_2(races flagrt.Value, num_races_to_count flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:210:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:210:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:211:49
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:211:29
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:211:19
		var let_result_57 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:212:28
			var tmp = flagrt.FnKeep(flagKw_age, races)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:109:12
			var if_result_56 flagrt.Value
			if flagrt.Eq(tmp, flagrt.NilValue) {
				if_result_56 = flagrt.NilValue
			} else {
				var let_result_55 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:111:19
					var tmp = flagrt.NotEmpty(tmp)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:109:12
					var if_result_54 flagrt.Value
					if flagrt.Eq(tmp, flagrt.NilValue) {
						if_result_54 = flagrt.NilValue
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:111:19
						if_result_54 = flagrt.ApplyFn(flagrt.FnMax, tmp)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:109:8
					let_result_55 = if_result_54
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:108:6
				if_result_56 = let_result_55
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:109:8
			let_result_57 = if_result_56
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:108:6
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:210:3
		return prologue.Merge_variadic(prologue.Select_keys_arity_2(flagrt.First(races), flagVec_3), flagrt.NewMap(flagKw_total, flagrt.Reduce(flagrt.NewFunction(flagrt.FnPlus), flagrt.Map(flagKw_points_scored, flagrt.Take(num_races_to_count, races))), flagKw_age, let_result_57, flagKw_events, races))
	}
}
func create_athlete_row_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("create_athlete_row expects exactly 2 arguments")
	}
	return create_athlete_row_arity_2(args[0], args[1])
}

// Returns a vector of unique race results (one per :race-name with the highest :points),
//
//	sorted by points in descending order (best performance first).
func distinct_by_race_max_points_arity_1(results flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:19
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:13
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:220:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
		return flagrt.SortBy(flagKw_points_scored, flagrt.NewFunction(flagrt.FnGt), flagrt.Map(prologue.Comp_variadic(prologue.Partial_variadic(flagrt.NewFunction(flagrt.FnApply), prologue.Max_key, flagKw_points_scored), prologue.Val), flagrt.FnGroupBy(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("fn expects exactly 1 arguments")
			}
			result := args[0]
			for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:220:43
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:220:31
				return flagrt.KeywordGet(flagrt.KeywordGet(result, flagKw_header), flagKw_race_name)
			}
		}), results)))
	}
}
func distinct_by_race_max_points_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("distinct_by_race_max_points expects exactly 1 arguments")
	}
	return distinct_by_race_max_points_arity_1(args[0])
}

func recent_enough_q_arity_1(race_date flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:228:3
		return flagrt.GoBind_runtime_TimeAfter.Fn(race_date, one_year_ago)
	}
}
func recent_enough_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("recent_enough_q expects exactly 1 arguments")
	}
	return recent_enough_q_arity_1(args[0])
}

// Hiccup [:head …] for result pages. Callers wrap this in burp/html5 + [:body].
func write_header_arity_1(title flagrt.Value) flagrt.Value {
	for {
		return flagrt.NewArray(flagKw_head, flagVec_4, flagVec_5, flagrt.NewArray(flagKw_title, title), flagVec_6)
	}
}
func write_header_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("write_header expects exactly 1 arguments")
	}
	return write_header_arity_1(args[0])
}

// Returns 'Race Name' or 'Race Name - Category' if category exists.
func name_and_category_arity_1(header flagrt.Value) flagrt.Value {
	for {
		var let_result_59 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:249:18
			var category = flagrt.KeywordGet(header, flagKw_category)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:250:14
			var name = flagrt.KeywordGet(header, flagKw_race_name)
			var if_result_58 flagrt.Value
			if flagrt.IsTruthy(category) {
				if_result_58 = flagrt.NewArray(name, flagStr____, flagVec_7, category)
			} else {
				if_result_58 = name
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:251:5
			let_result_59 = if_result_58
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:249:3
		return let_result_59
	}
}
func name_and_category_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("name_and_category expects exactly 1 arguments")
	}
	return name_and_category_arity_1(args[0])
}

// Write a file showing all races considered in the current scoring window. Returns the races for chaining.
func write_races_considered_arity_1(races flagrt.Value) flagrt.Value {
	for {
		var let_result_67 flagrt.Value
		{
			var title = "Races Considered"
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:258:25
			var date_formatter = flagrt.GoBind_packages_DateTimeFormatter.Fn(flagStr_yyyy_MM_dd)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:259:17
			var results = flagrt.FnKeep(flagKw_header, races)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:260:24
			var sorted_results = flagrt.SortBy(flagKw_date, flagrt.GoBind_runtime_TimeAfter, results)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:261:19
			var cup_races = flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("#() expects exactly 1 arguments")
				}
				__p1 := args[0]
				for {
					_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:261:32
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:261:27
					return flagrt.NewBool(flagrt.Ge(flagrt.KeywordGet(__p1, flagKw_race_points), flagLong_150))
				}
			}), sorted_results)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:262:21
			var other_races = flagrt.FnRemove(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("#() expects exactly 1 arguments")
				}
				__p1 := args[0]
				for {
					_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:262:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:262:29
					return flagrt.NewBool(flagrt.Ge(flagrt.KeywordGet(__p1, flagKw_race_points), flagLong_150))
				}
			}), sorted_results)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:263:18
			var race_row = flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				race := args[0]
				for {
					var let_result_61 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:264:31
						var name = name_and_category_arity_1(race)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:265:31
						var date = flagrt.KeywordGet(race, flagKw_date)
						var if_result_60 flagrt.Value
						if flagrt.IsTruthy(date) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:267:37
							if_result_60 = flagrt.GoBind_packages_DateTimeUnparse.Fn(date_formatter, date)
						} else {
							if_result_60 = flagrt.NewString("N/A")
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:266:35
						var date_str = if_result_60
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:269:33
						var points = flagrt.KeywordGet(race, flagKw_race_points)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:270:30
						var url = flagrt.KeywordGet(race, flagKw_url)
						let_result_61 = flagrt.NewArray(flagKw_tr, flagrt.NewArray(flagKw_td, flagrt.NewArray(flagKw_a, flagrt.NewMap(flagKw_href, url), name)), flagrt.NewArray(flagKw_td, date_str), flagrt.NewArray(flagKw_td_points, points))
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:264:20
					return let_result_61
				}
			})
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:275:20
			var race_table = flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 2 {
					panic("fn expects exactly 2 arguments")
				}
				rows := args[0]
				table_style := args[1]
				for {
					var let_result_63 flagrt.Value
					{
						var tmp = flagMap_3
						var if_result_62 flagrt.Value
						if flagrt.IsTruthy(table_style) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:124:18
							if_result_62 = flagrt.Assoc(tmp, flagKw_style, table_style)
						} else {
							if_result_62 = tmp
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:123:16
						let_result_63 = if_result_62
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:122:6
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:282:31
					return flagrt.NewArray(flagKw_table, let_result_63, flagVec_12, flagrt.NewArray(flagKw_tbody, flagrt.Map(race_row, rows)))
				}
			})
			var let_result_66 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:283:19
				var w = flagrt.GoBind_runtime_OpenWriter.Fn(flagStr_content_races_considered)
				let_result_66 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
					defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 0 {
							panic("fn expects exactly 0 arguments")
						}
						for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
							return prologue.Close_arity_1(w)
						}
					}))
					var let_result_65 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:287:14
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:290:33
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:291:22
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:292:21
						var if_result_64 flagrt.Value
						if flagrt.IsTruthy(flagrt.Seq(cup_races)) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:295:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:12
							if_result_64 = flagrt.NewArray(flagKw_div, flagVec_13, flagrt.Call(race_table, cup_races, flagStr_font_size__1_08em_))
						} else {
							if_result_64 = flagrt.NilValue
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:3
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:296:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:285:13
						var html_content = burp.Html5.Fn(flagMap_4, write_header_arity_1(flagrt.NewString(title)), flagrt.NewArray(flagKw_body, flagrt.NewArray(flagKw_h1, flagrt.NewString(title)), flagrt.NewArray(flagKw_p, flagStr_Generated__, flagrt.GoBind_runtime_TimeNow.Fn(), flagStr_____1, flagrt.NewLong(int64(flagrt.Count(sorted_results))), flagStr__races), if_result_64, flagrt.Call(race_table, other_races, flagrt.NilValue)))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:297:9
						let_result_65 = flagrt.Write(w, flagrt.Str(html_content))
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:284:7
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
					return let_result_65
				}()
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
			_ = let_result_66
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:298:49
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:298:5
			let_result_67 = flagrt.Println("Wrote races-considered.html with", flagrt.NewLong(int64(flagrt.Count(sorted_results))), "races")
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:257:3
		return let_result_67
	}
}
func write_races_considered_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("write_races_considered expects exactly 1 arguments")
	}
	return write_races_considered_arity_1(args[0])
}

func value_fn_arity_2(key flagrt.Value, value flagrt.Value) flagrt.Value {
	for {
		var let_result_68 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:307:19
			var transform = flagrt.Get(transformers, key, prologue.Identity)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:308:5
			let_result_68 = flagrt.Call(transform, value)
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:307:3
		return let_result_68
	}
}
func value_fn_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("value_fn expects exactly 2 arguments")
	}
	return value_fn_arity_2(args[0], args[1])
}

// Given a JSON file, read it into a race result. Much simpler than the CSV reads.
func read_json_race_arity_2(filename flagrt.Value, filter_date flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:313:3
		_ = flagrt.Println("reading", filename)
		var let_result_71 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:314:19
			var rdr = flagrt.GoBind_runtime_OpenFile.Fn(filename)
			let_result_71 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
				defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 0 {
						panic("fn expects exactly 0 arguments")
					}
					for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
						return prologue.Close_arity_1(rdr)
					}
				}))
				var let_result_70 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:315:23
					var header_line = flagrt.GoBind_runtime_ReadLine.Fn(rdr)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:316:24
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:316:93
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:316:18
					var header = flagrt.Conj(flagrt.GoBind_runtime_JSONReadStr.Fn(header_line, flagKw_key_fn, flagrt.NewFunction(flagrt.FnKeyword), flagKw_value_fn, value_fn), flagrt.NewMap(flagKw_url, to_url_arity_1(filename)))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:317:26
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:317:13
					var if_result_69 flagrt.Value
					if flagrt.IsTruthy(flagrt.Call(filter_date, flagrt.KeywordGet(header, flagKw_date))) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:319:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:12
						if_result_69 = distinct_separate_arity_2(header, flagrt.FnKeep(normalize_athlete, flagrt.GoBind_runtime_JSONRead.Fn(rdr, flagKw_key_fn, flagrt.NewFunction(flagrt.FnKeyword), flagKw_value_fn, value_fn)))
					} else {
						if_result_69 = flagrt.NilValue
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:3
					let_result_70 = if_result_69
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:315:5
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
				return let_result_70
			}()
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
		return let_result_71
	}
}
func read_json_race_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("read_json_race expects exactly 2 arguments")
	}
	return read_json_race_arity_2(args[0], args[1])
}

func read_race_arity_2(filename flagrt.Value, keep_race_q flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:325:3
		_ = flagrt.Println("reading ", filename)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:327:5
		var if_result_73 flagrt.Value
		if strings.HasSuffix(flagrt.Str(filename), ".csv") {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:327:33
			if_result_73 = read_csv_race_arity_2(filename, keep_race_q)
		} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:328:5
			var if_result_72 flagrt.Value
			if strings.HasSuffix(flagrt.Str(filename), ".json") {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:328:34
				if_result_72 = read_json_race_arity_2(filename, keep_race_q)
			} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:329:11
				if_result_72 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:329:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:329:11
					flagrt.Throw(flagrt.NewMap(flagrt.NewKeyword("message"), flagrt.NewString("Unsupported file type. Only .csv and .json are supported."), flagrt.NewKeyword("data"), flagrt.NewMap(flagKw_filename, filename)))
					return flagrt.NilValue
				}()
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
			if_result_73 = if_result_72
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
		return if_result_73
	}
}
func read_race_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("read_race expects exactly 2 arguments")
	}
	return read_race_arity_2(args[0], args[1])
}

// Build the athlete result sheet for one sex from race maps.
//
//	Category rules determine foreign filtering, point minimum, and races to count.
func compute_sex_results_arity_3(races flagrt.Value, sex flagrt.Value, category_rules flagrt.Value) flagrt.Value {
	for {
		var let_result_80 flagrt.Value
		{
			var __bind0 = category_rules
			var include_foreign_q = flagrt.Get(__bind0, flagrt.NewKeyword("include-foreign?"))
			var min_race_points = flagrt.Get(__bind0, flagrt.NewKeyword("min-race-points"))
			var races_to_count = flagrt.Get(__bind0, flagrt.NewKeyword("races-to-count"))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:360:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
			let_result_80 = flagrt.Vec(flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("#() expects exactly 1 arguments")
				}
				__p1 := args[0]
				for {
					_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:371:15
					return create_athlete_row_arity_2(__p1, races_to_count)
				}
			}), flagrt.Map(distinct_by_race_max_points, flagrt.FnMapCat(partition_athlete, flagrt.FnMapCat(flagrt.NewFunction(flagrt.FnRest), flagrt.FnGroupBy(flagKw_name, flagrt.FnMapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				race := args[0]
				for {
					var let_result_79 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:361:33
						var header = flagrt.KeywordGet(race, flagKw_header)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:362:33
						var points = flagrt.KeywordGet(header, flagKw_race_points)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:363:28
						var if_result_78 flagrt.Value
						if flagrt.Ge(points, min_race_points) {
							var let_result_77 flagrt.Value
							{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:364:49
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
								var race_athletes = flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
									if len(args) != 1 {
										panic("#() expects exactly 1 arguments")
									}
									__p1 := args[0]
									for {
										_ = __p1
										var let_result_76 flagrt.Value
										{
											var or_tmp = include_foreign_q
											var if_result_75 flagrt.Value
											if flagrt.IsTruthy(or_tmp) {
												if_result_75 = or_tmp
											} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:365:84
												var if_result_74 bool
												if flagrt.IsTruthy(flagrt.KeywordGet(__p1, flagKw_foreign)) {
													if_result_74 = false
												} else {
													if_result_74 = true
												}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:235:3
												if_result_75 = flagrt.NewBool(if_result_74)
											}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
											let_result_76 = if_result_75
										}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
										return let_result_76
									}
								}), flagrt.Call(sex, race))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:366:26
								let_result_77 = add_scores_and_rank_arity_2(race_athletes, header)
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:364:24
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:12
							if_result_78 = let_result_77
						} else {
							if_result_78 = flagrt.NilValue
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:20:3
						let_result_79 = if_result_78
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:361:20
					return let_result_79
				}
			}), races)))))))
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:358:3
		return let_result_80
	}
}
func compute_sex_results_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 3 {
		panic("compute_sex_results expects exactly 3 arguments")
	}
	return compute_sex_results_arity_3(args[0], args[1], args[2])
}

func load_recent_races_arity_0() flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:375:3
		return func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:375:14
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
			__doto := flagrt.FnKeep(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("#() expects exactly 1 arguments")
				}
				__p1 := args[0]
				for {
					_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:376:20
					return read_race_arity_2(__p1, recent_enough_q)
				}
			}), scan_directories_arity_0())
			_ = flagrt.Call(write_races_considered, __doto)
			return __doto
		}()
	}
}
func load_recent_races_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("load_recent_races expects exactly 0 arguments")
	}
	return load_recent_races_arity_0()
}

func compute_overall_result_sheet_from_races_arity_2(races flagrt.Value, category_key flagrt.Value) flagrt.Value {
	for {
		var let_result_81 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:380:24
			var category_rules = flagrt.Get(categories, category_key)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:381:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:382:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:383:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:384:18
			let_result_81 = flagrt.NewMap(flagKw_male, compute_sex_results_arity_3(races, flagKw_male, category_rules), flagKw_female, compute_sex_results_arity_3(races, flagKw_female, category_rules), flagKw_non_binary, compute_sex_results_arity_3(races, flagKw_non_binary, category_rules), flagKw_all, compute_sex_results_arity_3(races, flagKw_all, category_rules))
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:380:3
		return let_result_81
	}
}
func compute_overall_result_sheet_from_races_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("compute_overall_result_sheet_from_races expects exactly 2 arguments")
	}
	return compute_overall_result_sheet_from_races_arity_2(args[0], args[1])
}

func format_points_arity_1(points flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:387:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:387:3
		return flagrt.NewString(flagrt.Format("%.2f", flagrt.Double(points)))
	}
}
func format_points_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("format_points expects exactly 1 arguments")
	}
	return format_points_arity_1(args[0])
}

// Take the sequence of sorted athletes, break it up into tie groups and alternate
//
//	colors for the groups to make them more clearly visible.
func add_row_ranks_arity_1(sorted_athletes flagrt.Value) flagrt.Value {
	for {
		var let_result_86 flagrt.Value
		{
			var c1 = "#d8dbff"
			var c2 = "#fdf4f8"
			var next_color = flagrt.NewMap(flagrt.NewString(c1), flagrt.NewString(c2), flagrt.NewString(c2), flagrt.NewString(c1), flagrt.NilValue, flagrt.NewString(c1))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:400:7
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:398:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:398:47
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:398:41
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:86:11
			let_result_86 = flagrt.Reverse(flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 2 {
					panic("fn expects exactly 2 arguments")
				}
				acc := args[0]
				ath := args[1]
				for {
					var let_result_85 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:401:20
						var prev = flagrt.First(acc)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:402:30
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:402:43
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:402:27
						var same_points = flagrt.Eq(flagrt.KeywordGet(ath, flagKw_total), flagrt.KeywordGet(prev, flagKw_total))
						var if_result_84 flagrt.Value
						if same_points {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:405:43
							var let_result_83 flagrt.Value
							{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:405:68
								var or_tmp = flagrt.KeywordGet(prev, flagKw_color)
								var if_result_82 flagrt.Value
								if flagrt.IsTruthy(or_tmp) {
									if_result_82 = or_tmp
								} else {
									if_result_82 = flagKw_blue
								}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
								let_result_83 = if_result_82
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:405:14
							if_result_84 = flagrt.Assoc(ath, flagKw_tie_, flagrt.NewBool(true), flagKw_index, flagrt.KeywordGet(prev, flagKw_index), flagKw_color, let_result_83)
						} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:406:44
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:406:32
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:406:14
							if_result_84 = flagrt.Assoc(ath, flagKw_color, flagrt.Call(next_color, flagrt.KeywordGet(prev, flagKw_color)))
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:404:12
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:403:11
						let_result_85 = flagrt.Cons(if_result_84, acc)
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:401:9
					return let_result_85
				}
			}), flagrt.NilValue, flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 2 {
					panic("fn expects exactly 2 arguments")
				}
				a := args[0]
				i := args[1]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:398:21
					return flagrt.Assoc(i, flagKw_index, a)
				}
			}), flagrt.Rest(flagrt.Range()), sorted_athletes)))
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:393:3
		return let_result_86
	}
}
func add_row_ranks_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("add_row_ranks expects exactly 1 arguments")
	}
	return add_row_ranks_arity_1(args[0])
}

// Turn an athlete entry into an HTML row using Hiccup.
func make_athlete_table_row_arity_1(athlete flagrt.Value) flagrt.Value {
	for {
		var let_result_91 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:412:22
			var athlete_name = flagrt.KeywordGet(athlete, flagKw_name)
			var let_result_88 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:413:17
				var or_tmp = flagrt.KeywordGet(athlete, flagKw_age)
				var if_result_87 flagrt.Value
				if flagrt.IsTruthy(or_tmp) {
					if_result_87 = or_tmp
				} else {
					if_result_87 = flagrt.NewString("N/A")
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
				let_result_88 = if_result_87
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
			var age = let_result_88
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:414:30
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:414:15
			var total = format_points_arity_1(flagrt.KeywordGet(athlete, flagKw_total))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:415:16
			var events = flagrt.KeywordGet(athlete, flagKw_events)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:416:15
			var color = flagrt.KeywordGet(athlete, flagKw_color)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:417:26
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:417:21
			var event_cells = flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				ev := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:419:48
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:419:29
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:421:55
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:421:40
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:422:43
					return flagrt.NewArray(flagKw_div, name_and_category_arity_1(flagrt.KeywordGet(ev, flagKw_header)), flagVec_15, flagStr_Points__, format_points_arity_1(flagrt.KeywordGet(ev, flagKw_points_scored)), flagVec_7, flagStr_rank_, flagrt.KeywordGet(ev, flagKw_overall_rank))
				}
			}), events)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:424:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:425:16
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:425:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:428:37
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:428:17
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:428:6
			let_result_91 = flagrt.NewArray(flagKw_tr, flagrt.NewMap(flagKw_style, flagrt.NewString(flagrt.Str("background-color:", color, ";"))), flagrt.NewArray(flagKw_td, flagrt.NewString(flagrt.Str(flagrt.KeywordGet(athlete, flagKw_index), ". ", athlete_name))), flagrt.NewArray(flagKw_td, age), flagrt.NewArray(flagKw_td_points, total), func() flagrt.Value {
				return flagrt.MapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 1 {
						panic("for binding expects exactly one value")
					}
					cell := args[0]
					var let_result_90 flagrt.Value
					{
						var or_tmp = cell
						var if_result_89 flagrt.Value
						if flagrt.IsTruthy(or_tmp) {
							if_result_89 = or_tmp
						} else {
							if_result_89 = flagrt.NewString("")
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:31:8
						let_result_90 = if_result_89
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:30:6
					return flagrt.NewArray(flagrt.NewArray(flagKw_td, let_result_90))
				}), flagrt.Concat(event_cells, flagrt.Repeat(flagLong_10, flagStr_)))
			}())
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:412:3
		return let_result_91
	}
}
func make_athlete_table_row_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("make_athlete_table_row expects exactly 1 arguments")
	}
	return make_athlete_table_row_arity_1(args[0])
}

// Filename fragment for an age range; nil means all ages.
func age_range_str_arity_1(age_range flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:434:7
		var if_result_92 string
		if flagrt.IsTruthy(flagrt.SeqPredicate(age_range)) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:435:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:435:32
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:435:5
			if_result_92 = flagrt.Str(flagrt.First(age_range), "-", prologue.Second_arity_1(age_range))
		} else {
			if_result_92 = "all"
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:434:3
		return flagrt.NewString(if_result_92)
	}
}
func age_range_str_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("age_range_str expects exactly 1 arguments")
	}
	return age_range_str_arity_1(args[0])
}

// content/{sex}-{age}-{category}.html
func sheet_filename_arity_3(sex flagrt.Value, age_range flagrt.Value, category_key flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:442:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:442:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:442:60
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:442:8
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:441:3
		return flagrt.NewString(flagrt.Str("content/", flagrt.GoBind_packages_StringJoin.Fn(flagStr___3, flagrt.NewArray(flagrt.NewString(flagrt.Name(sex)), age_range_str_arity_1(age_range), flagrt.NewString(flagrt.Name(category_key)))), ".html"))
	}
}
func sheet_filename_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 3 {
		panic("sheet_filename expects exactly 3 arguments")
	}
	return sheet_filename_arity_3(args[0], args[1], args[2])
}

func gender_tab_label_arity_1(sex flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:447:5
		var if_result_96 flagrt.Value
		if flagrt.Eq(sex, flagKw_male) {
			if_result_96 = flagrt.NewString("Male")
		} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:448:5
			var if_result_95 flagrt.Value
			if flagrt.Eq(sex, flagKw_female) {
				if_result_95 = flagrt.NewString("Female")
			} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:449:5
				var if_result_94 flagrt.Value
				if flagrt.Eq(sex, flagKw_non_binary) {
					if_result_94 = flagrt.NewString("Non-binary")
				} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:450:5
					var if_result_93 flagrt.Value
					if flagrt.Eq(sex, flagKw_all) {
						if_result_93 = flagrt.NewString("All")
					} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:451:27
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:451:11
						if_result_93 = flagrt.GoBind_packages_StringCapitalize.Fn(flagrt.NewString(flagrt.Name(sex)))
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
					if_result_94 = if_result_93
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
				if_result_95 = if_result_94
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
			if_result_96 = if_result_95
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:61:6
		return if_result_96
	}
}
func gender_tab_label_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("gender_tab_label expects exactly 1 arguments")
	}
	return gender_tab_label_arity_1(args[0])
}

func age_tab_label_arity_1(age_range flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:454:7
		var if_result_99 string
		if flagrt.IsNil(age_range) {
			if_result_99 = "All"
		} else {
			var let_result_98 string
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:456:14
				var lo = flagrt.First(age_range)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:457:14
				var hi = prologue.Second_arity_1(age_range)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:458:11
				var if_result_97 string
				if flagrt.Eq(lo, flagLong_0) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:459:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:459:9
					if_result_97 = flagrt.Str("Under ", flagrt.Inc(hi))
				} else {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:460:9
					if_result_97 = flagrt.Str(lo, "–", hi)
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:458:7
				let_result_98 = if_result_97
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:456:5
			if_result_99 = let_result_98
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:454:3
		return flagrt.NewString(if_result_99)
	}
}
func age_tab_label_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("age_tab_label expects exactly 1 arguments")
	}
	return age_tab_label_arity_1(args[0])
}

func html_option_arity_2(value flagrt.Value, label flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:463:3
		return flagrt.NewString(flagrt.Str("<option value=\"", value, "\">", label, "</option>"))
	}
}
func html_option_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("html_option expects exactly 2 arguments")
	}
	return html_option_arity_2(args[0], args[1])
}

// Writes pre-ranked athletes to an HTML file as a simple table using Hiccup.
func print_to_file_arity_4(athletes flagrt.Value, sex flagrt.Value, age_range flagrt.Value, category_key flagrt.Value) flagrt.Value {
	for {
		var let_result_103 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:468:18
			var filename = sheet_filename_arity_3(sex, age_range, category_key)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:469:41
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:469:26
			var category_display = flagrt.KeywordGet(flagrt.Get(categories, category_key), flagKw_display_name)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:470:20
			var if_result_100 string
			if flagrt.IsTruthy(age_range) {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:472:35
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:472:57
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:472:22
				if_result_100 = flagrt.Str("Ages ", flagrt.First(age_range), "–", prologue.Second_arity_1(age_range))
			} else {
				if_result_100 = "All Ages"
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:471:20
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:470:15
			var title = flagrt.Str(gender_tab_label_arity_1(sex), " — ", if_result_100, " — ", category_display)
			var let_result_102 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:476:19
				var w = flagrt.GoBind_runtime_OpenWriter.Fn(filename)
				let_result_102 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
					defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 0 {
							panic("fn expects exactly 0 arguments")
						}
						for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
							return prologue.Close_arity_1(w)
						}
					}))
					var let_result_101 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:480:14
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:483:33
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:484:22
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:491:26
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:491:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:494:17
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:478:13
						var html_content = burp.Html5.Fn(flagMap_4, write_header_arity_1(flagrt.NewString(title)), flagrt.NewArray(flagKw_body, flagrt.NewArray(flagKw_h1, flagrt.NewString(title)), flagrt.NewArray(flagKw_p, flagStr_Generated__, flagrt.GoBind_runtime_TimeNow.Fn(), flagStr_____1, flagrt.NewLong(int64(flagrt.Count(athletes))), flagStr__athletes), flagrt.NewArray(flagKw_table, flagrt.NewArray(flagKw_thead, flagrt.NewArray(flagKw_tr, flagVec_16, flagVec_17, flagVec_18, func() flagrt.Value {
							return flagrt.MapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
								if len(args) != 1 {
									panic("for binding expects exactly one value")
								}
								i := args[0]
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:492:25
								return flagrt.NewArray(flagrt.NewArray(flagKw_th, flagrt.NewString(flagrt.Str("Event ", i))))
							}), flagrt.Range(flagLong_1, flagLong_11))
						}())), flagrt.NewArray(flagKw_tbody, func() flagrt.Value {
							return flagrt.MapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
								if len(args) != 1 {
									panic("for binding expects exactly one value")
								}
								athlete := args[0]
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:495:19
								return flagrt.NewArray(make_athlete_table_row_arity_1(athlete))
							}), athletes)
						}()))))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:496:9
						let_result_101 = flagrt.Write(w, flagrt.Str(html_content))
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:477:7
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
					return let_result_101
				}()
			}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
			_ = let_result_102
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:497:49
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:497:5
			let_result_103 = flagrt.Println("Wrote HTML table to", filename, "—", flagrt.NewLong(int64(flagrt.Count(athletes))), "rows")
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:468:3
		return let_result_103
	}
}
func print_to_file_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 4 {
		panic("print_to_file expects exactly 4 arguments")
	}
	return print_to_file_arity_4(args[0], args[1], args[2], args[3])
}

// Gender/age/category browser. Sex options come from gender-fields.
func index_page_html_arity_0() flagrt.Value {
	for {
		var let_result_104 string
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:505:33
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:505:28
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:504:18
			var sex_opts = flagrt.GoBind_packages_StringJoin.Fn(flagStr________, flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				sex := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:506:48
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:506:59
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:506:35
					return html_option_arity_2(flagrt.NewString(flagrt.Name(sex)), gender_tab_label_arity_1(sex))
				}
			}), gender_fields))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:509:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:510:39
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:510:34
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:509:28
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:508:18
			var age_opts = flagrt.GoBind_packages_StringJoin.Fn(flagStr________, flagrt.Cons(html_option_arity_2(flagStr_all, flagStr_All), flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				r := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:511:54
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:511:72
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:511:41
					return html_option_arity_2(age_range_str_arity_1(r), age_tab_label_arity_1(r))
				}
			}), age_ranges)))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:514:33
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:514:28
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:513:18
			var cat_opts = flagrt.GoBind_packages_StringJoin.Fn(flagStr________, flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				k := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:515:48
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:515:72
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:515:57
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:515:35
					return html_option_arity_2(flagrt.NewString(flagrt.Name(k)), flagrt.KeywordGet(flagrt.Get(categories, k), flagKw_display_name))
				}
			}), category_fields))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:517:5
			let_result_104 = flagrt.Str("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n", "<meta charset=\"UTF-8\" />\n", "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"/>\n", "<title>Race Results Browser</title>\n", "<style>\n", "body { font-family: system-ui, -apple-system, sans-serif; margin: 0; background: #f8f9fa; min-height: 100vh; }\n", ".container { max-width: 1400px; margin: 0 auto; padding: 1rem; }\n", ".controls { background: white; padding: 1.2rem 1.5rem; border-bottom: 1px solid #ddd; box-shadow: 0 2px 8px rgba(0,0,0,0.08); position: sticky; top: 0; z-index: 10; }\n", ".controls label { font-weight: 600; margin-right: 0.8rem; color: #444; }\n", "select { padding: 0.6rem 1rem; font-size: 1rem; border: 1px solid #ccc; border-radius: 6px; background: white; margin-right: 1.5rem; min-width: 140px; }\n", ".content { padding: 1.5rem; background: white; min-height: 70vh; border-radius: 8px; margin-top: 1rem; box-shadow: 0 2px 10px rgba(0,0,0,0.06); }\n", ".loading, .error { padding: 2rem; text-align: center; }\n", ".error { color: #c0392b; font-weight: 500; }\n", "</style>\n</head>\n<body>\n", "<div class=\"container\">\n", "  <div class=\"controls\">\n", "    <label>Sex:</label>\n", "    <select id=\"sex\">\n      ", sex_opts, "\n    </select>\n", "    <label>Age:</label>\n", "    <select id=\"age\">\n      ", age_opts, "\n    </select>\n", "    <label>Category:</label>\n", "    <select id=\"category\">\n      ", cat_opts, "\n    </select>\n", "    <a href='races-considered.html'>Races Considered</a>\n", "  </div>\n", "  <div id=\"content\" class=\"content\">\n", "    <div class=\"loading\">Select filters to load results...</div>\n", "  </div>\n</div>\n", "<script>\n", "document.addEventListener('DOMContentLoaded', () => {\n", "  const sexSel = document.getElementById('sex');\n", "  const ageSel = document.getElementById('age');\n", "  const categorySel = document.getElementById('category');\n", "  const contentDiv = document.getElementById('content');\n", "  [sexSel, ageSel, categorySel].forEach(sel => sel.addEventListener('change', loadResults));\n", "  loadResults();\n", "  function loadResults() {\n", "    const filename = sexSel.value + '-' + ageSel.value + '-' + categorySel.value + '.html';\n", "    contentDiv.innerHTML = '<div class=\"loading\">Loading ' + filename + '...</div>';\n", "    fetch(filename).then(response => {\n", "      if (!response.ok) throw new Error('File not found: ' + filename);\n", "      return response.text();\n", "    }).then(html => { contentDiv.innerHTML = html; }).catch(err => {\n", "      contentDiv.innerHTML = '<div class=\"error\">Could not load ' + filename + '<br><small>' + err + '</small></div>';\n", "    });\n", "  }\n", "});\n", "</script>\n</body>\n</html>\n")
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:504:3
		return flagrt.NewString(let_result_104)
	}
}
func index_page_html_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("index_page_html expects exactly 0 arguments")
	}
	return index_page_html_arity_0()
}

// Write content/index.html with Male, Female, Non-binary, and All gender tabs.
func write_index_arity_0() flagrt.Value {
	for {
		var let_result_105 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:569:17
			var w = flagrt.GoBind_runtime_OpenWriter.Fn(flagStr_content_index_html)
			let_result_105 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:8
				defer flagrt.Call(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 0 {
						panic("fn expects exactly 0 arguments")
					}
					for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:222:22
						return prologue.Close_arity_1(w)
					}
				}))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:570:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:570:5
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:219:9
				return flagrt.Write(w, flagrt.Str(index_page_html_arity_0()))
			}()
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:221:6
		_ = let_result_105
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:571:3
		return flagrt.Println("Wrote content/index.html")
	}
}
func write_index_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("write_index expects exactly 0 arguments")
	}
	return write_index_arity_0()
}

func filter_ages_arity_2(athletes flagrt.Value, __arg1 flagrt.Value) flagrt.Value {
	for {
		var __dseq0 = flagrt.SeqFirst(__arg1)
		var min_age = __dseq0
		var __dseq1 = flagrt.SeqFirst(flagrt.SeqRest(__arg1))
		var max_age = __dseq1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:574:11
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:574:3
		return flagrt.Filter(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("fn expects exactly 1 arguments")
			}
			athlete := args[0]
			for {
				var let_result_110 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:575:23
					var age = flagrt.KeywordGet(athlete, flagKw_age)
					var let_result_109 flagrt.Value
					{
						var and_tmp = age
						var if_result_108 flagrt.Value
						if flagrt.IsTruthy(and_tmp) {
							var let_result_107 bool
							{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:576:24
								var and_tmp = flagrt.Le(age, max_age)
								var if_result_106 bool
								if and_tmp {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:576:41
									if_result_106 = flagrt.Ge(age, min_age)
								} else {
									if_result_106 = and_tmp
								}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:42:8
								let_result_107 = if_result_106
							}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:41:6
							if_result_108 = flagrt.NewBool(let_result_107)
						} else {
							if_result_108 = and_tmp
						}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:45:8
						let_result_109 = if_result_108
					}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:44:6
					let_result_110 = let_result_109
				}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:575:13
				return let_result_110
			}
		}), athletes)
	}
}
func filter_ages_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("filter_ages expects exactly 2 arguments")
	}
	return filter_ages_arity_2(args[0], args[1])
}

// Generate all output sheets; intended for REPL use.
func make_sheets_arity_0() flagrt.Value {
	for {
		var let_result_112 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:582:15
			var races = load_recent_races_arity_0()
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:584:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:586:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:584:18
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:584:9
			var results_by_category = flagrt.Into(flagMap_3, flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				cat_key := args[0]
				for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:585:34
					return flagrt.NewArray(cat_key, compute_overall_result_sheet_from_races_arity_2(races, cat_key))
				}
			}), flagrt.FnKeys(categories)))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:587:5
			_ = flagrt.Println(races)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:588:5
			_ = func() flagrt.Value {
				_ = flagrt.DoAll(func() flagrt.Value {
					return flagrt.MapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 1 {
							panic("doseq binding expects exactly one value")
						}
						sex := args[0]
						return func() flagrt.Value {
							return flagrt.MapCat(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
								if len(args) != 1 {
									panic("doseq binding expects exactly one value")
								}
								cat_key := args[0]
								return func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:590:37
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:590:48
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:590:7
									_ = flagrt.Println("Writing sheets for", flagrt.Name(sex), flagrt.Name(cat_key))
									var let_result_111 flagrt.Value
									{
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:591:22
										var athletes = prologue.Get_in_arity_2(results_by_category, flagrt.NewArray(cat_key, sex))
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:592:20
										var sorted = flagrt.SortBy(flagKw_total, flagrt.NewFunction(flagrt.FnGt), athletes)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:593:24
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:593:9
										_ = print_to_file_arity_4(add_row_ranks_arity_1(sorted), sex, flagrt.NilValue, cat_key)
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:595:15
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:595:10
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:594:9
										let_result_111 = flagrt.FnDorun(flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
											if len(args) != 1 {
												panic("fn expects exactly 1 arguments")
											}
											range_ := args[0]
											for {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:596:47
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:596:32
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:596:17
												return print_to_file_arity_4(add_row_ranks_arity_1(filter_ages_arity_2(sorted, range_)), sex, range_, cat_key)
											}
										}), age_ranges))
									}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:591:7
									_ = let_result_111
									return flagrt.NewArray()
								}()
							}), category_fields)
						}()
					}), gender_fields)
				}())
				return flagrt.NilValue
			}()
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:598:5
			let_result_112 = write_index_arity_0()
		}
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:582:3
		return let_result_112
	}
}
func make_sheets_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 0 {
		panic("make_sheets expects exactly 0 arguments")
	}
	return make_sheets_arity_0()
}

func flag_main_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 0 {
		panic("flag_main expects at least 0 arguments")
	}
	var __rest0 = flagrt.NewArray(args[0:]...)
	for {
		_ = __rest0
		var _args = __rest0
		_ = _args
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:602:3
		_ = flagrt.Println("in main")
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:603:3
		return make_sheets_arity_0()
	}
}

// An infinite series of fractions, of the form 5/5 5/6 5/7 5/8 ...
var fractions = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:6:23
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:6:3
	return flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
		if len(args) != 1 {
			panic("#() expects exactly 1 arguments")
		}
		__p1 := args[0]
		for {
			_ = __p1
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:6:14
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:6:8
			return flagrt.Div(flagLong_5, flagrt.Add(flagLong_5, __p1))
		}
	}), flagrt.Range())
}()
var get_scores_list = flagrt.NewFunction(get_scores_list_variadic)
var gender_from_string = flagrt.NewFunction(gender_from_string_variadic)
var get_sex_from_string = gender_from_string
var safe_parse_int = flagrt.NewFunction(safe_parse_int_variadic)
var process_lines = flagrt.NewFunction(process_lines_variadic)
var name_translator_factory = flagrt.NewFunction(name_translator_factory_variadic)
var foreign_marker_factory = flagrt.NewFunction(foreign_marker_factory_variadic)
var translate_name = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:66:21
	return name_translator_factory_arity_0()
}()
var foreign_name_q = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:67:20
	return foreign_marker_factory_arity_0()
}()
var normalize_athlete = flagrt.NewFunction(normalize_athlete_variadic)
var athlete_from_row = flagrt.NewFunction(athlete_from_row_variadic)
var parse_date = flagrt.GoBind_packages_DateFromString
var parse_name_and_category = flagrt.NewFunction(parse_name_and_category_variadic)
var to_url = flagrt.NewFunction(to_url_variadic)
var distinct_by_key = flagrt.NewFunction(distinct_by_key_variadic)
var distinct_athletes = flagrt.NewFunction(distinct_athletes_variadic)
var add_scores_and_rank = flagrt.NewFunction(add_scores_and_rank_variadic)

// Scored fields. :all is every athlete in finish order; others are one gender.
var gender_fields = flagVec_1
var athletes_for_gender = flagrt.NewFunction(athletes_for_gender_variadic)
var distinct_separate = flagrt.NewFunction(distinct_separate_variadic)
var get_race_from_csv_strings = flagrt.NewFunction(get_race_from_csv_strings_variadic)
var trim_and_upper = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:155:21
	return prologue.Comp_variadic(flagrt.GoBind_packages_StringTrim, flagrt.GoBind_packages_StringUpperCase)
}()
var clean_line = flagrt.NewFunction(clean_line_variadic)
var read_csv_file_into = flagrt.NewFunction(read_csv_file_into_variadic)
var scan_directories = flagrt.NewFunction(scan_directories_variadic)
var read_csv_race = flagrt.NewFunction(read_csv_race_variadic)
var partition_when = flagrt.NewFunction(partition_when_variadic)
var ages_compatible_q = flagrt.NewFunction(ages_compatible_q_variadic)
var partition_athlete = flagrt.NewFunction(partition_athlete_variadic)
var create_athlete_row = flagrt.NewFunction(create_athlete_row_variadic)
var distinct_by_race_max_points = flagrt.NewFunction(distinct_by_race_max_points_variadic)
var one_year_ago = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:225:12
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:225:20
//line /Users/davidhanley/projects/FLAG/examples/FRS/frs.flag:225:3
	return flagrt.GoBind_runtime_TimeMinus.Fn(flagrt.GoBind_runtime_TimeNow.Fn(), flagrt.GoBind_runtime_TimeYears.Fn(flagLong_1))
}()
var recent_enough_q = flagrt.NewFunction(recent_enough_q_variadic)
var write_header = flagrt.NewFunction(write_header_variadic)
var name_and_category = flagrt.NewFunction(name_and_category_variadic)
var write_races_considered = flagrt.NewFunction(write_races_considered_variadic)
var transformers = flagrt.NewMap(flagKw_date, flagrt.GoBind_packages_DateFromString, flagKw_name, trim_and_upper, flagKw_sex, get_sex_from_string, flagKw_gender, get_sex_from_string)
var value_fn = flagrt.NewFunction(value_fn_variadic)
var read_json_race = flagrt.NewFunction(read_json_race_variadic)
var read_race = flagrt.NewFunction(read_race_variadic)

// Map of category keywords to their rules: :include-foreign?, :min-race-points, :races-to-count
var categories = flagMap_8

// Stable category order for sheets and the index dropdown.
var category_fields = flagVec_14
var compute_sex_results = flagrt.NewFunction(compute_sex_results_variadic)
var load_recent_races = flagrt.NewFunction(load_recent_races_variadic)
var compute_overall_result_sheet_from_races = flagrt.NewFunction(compute_overall_result_sheet_from_races_variadic)
var format_points = flagrt.NewFunction(format_points_variadic)
var add_row_ranks = flagrt.NewFunction(add_row_ranks_variadic)
var make_athlete_table_row = flagrt.NewFunction(make_athlete_table_row_variadic)
var age_range_str = flagrt.NewFunction(age_range_str_variadic)
var sheet_filename = flagrt.NewFunction(sheet_filename_variadic)
var gender_tab_label = flagrt.NewFunction(gender_tab_label_variadic)
var age_tab_label = flagrt.NewFunction(age_tab_label_variadic)
var html_option = flagrt.NewFunction(html_option_variadic)
var print_to_file = flagrt.NewFunction(print_to_file_variadic)
var age_ranges = flagVec_29
var index_page_html = flagrt.NewFunction(index_page_html_variadic)
var write_index = flagrt.NewFunction(write_index_variadic)
var filter_ages = flagrt.NewFunction(filter_ages_variadic)
var make_sheets = flagrt.NewFunction(make_sheets_variadic)
var flag_main = flagrt.NewFunction(flag_main_variadic)
var flagLong_5 = flagrt.NewLong(5)
var flagStr__ = flagrt.NewString("*")
var flagStr_ = flagrt.NewString("")
var flagStr_NON = flagrt.NewString("NON")
var flagStr_BINARY = flagrt.NewString("BINARY")
var flagKw_non_binary = flagrt.NewKeyword("non-binary")
var flagChar = flagrt.NewString("M")
var flagKw_male = flagrt.NewKeyword("male")
var flagChar_1 = flagrt.NewString("F")
var flagKw_female = flagrt.NewKeyword("female")
var flagChar_2 = flagrt.NewString("N")
var flagKw_none = flagrt.NewKeyword("none")
var flagStr___1 = flagrt.NewString("#")
var flagStr_TowerRunningRaceData_tra = flagrt.NewString("TowerRunningRaceData/translate.dat")
var flagStr___2 = flagrt.NewString(",")
var flagLong_2 = flagrt.NewLong(2)
var flagStr_TowerRunningRaceData_for = flagrt.NewString("TowerRunningRaceData/foreign.dat")
var flagKw_name = flagrt.NewKeyword("name")
var flagKw_foreign = flagrt.NewKeyword("foreign")
var flagKw_sex = flagrt.NewKeyword("sex")
var flagKw_age = flagrt.NewKeyword("age")
var flagKw_race_name = flagrt.NewKeyword("race-name")
var flagKw_category = flagrt.NewKeyword("category")
var flagVec = flagrt.NewArray(flagKw_race_name, flagKw_category)
var flagStr___3 = flagrt.NewString("-")
var flagStr___4 = flagrt.NewString("/")
var flagSet = flagrt.NewSet()
var flagKw_header = flagrt.NewKeyword("header")
var flagKw_points_scored = flagrt.NewKeyword("points-scored")
var flagKw_overall_rank = flagrt.NewKeyword("overall-rank")
var flagKw_race_points = flagrt.NewKeyword("race-points")
var flagKw_all = flagrt.NewKeyword("all")
var flagVec_1 = flagrt.NewArray(flagKw_male, flagKw_female, flagKw_non_binary, flagKw_all)
var flagKw_date = flagrt.NewKeyword("date")
var flagKw_url = flagrt.NewKeyword("url")
var flagKw_keep_blank_lines = flagrt.NewKeyword("keep-blank-lines")
var flagMap = flagrt.NewMap(flagKw_keep_blank_lines, flagrt.NewBool(true))
var flagStr__csv = flagrt.NewString(".csv")
var flagStr__json = flagrt.NewString(".json")
var flagKw_filename = flagrt.NewKeyword("filename")
var flagStr_TowerRunningRaceData = flagrt.NewString("TowerRunningRaceData")
var flagVec_2 = flagrt.NewArray()
var flagLong_1 = flagrt.NewLong(1)
var flagVec_3 = flagrt.NewArray(flagKw_name, flagKw_sex, flagKw_foreign)
var flagKw_total = flagrt.NewKeyword("total")
var flagKw_events = flagrt.NewKeyword("events")
var flagKw_head = flagrt.NewKeyword("head")
var flagKw_meta = flagrt.NewKeyword("meta")
var flagKw_charset = flagrt.NewKeyword("charset")
var flagStr_UTF_8 = flagrt.NewString("UTF-8")
var flagMap_1 = flagrt.NewMap(flagKw_charset, flagStr_UTF_8)
var flagVec_4 = flagrt.NewArray(flagKw_meta, flagMap_1)
var flagStr_viewport = flagrt.NewString("viewport")
var flagKw_content = flagrt.NewKeyword("content")
var flagStr_width_device_width__init = flagrt.NewString("width=device-width, initial-scale=1.0")
var flagMap_2 = flagrt.NewMap(flagKw_name, flagStr_viewport, flagKw_content, flagStr_width_device_width__init)
var flagVec_5 = flagrt.NewArray(flagKw_meta, flagMap_2)
var flagKw_title = flagrt.NewKeyword("title")
var flagKw_style = flagrt.NewKeyword("style")
var flagStr_body___font_family__Aria = flagrt.NewString("body { font-family: Arial, sans-serif; margin: 2em; }\n           h1 { text-align: center; }\n           table { border-collapse: collapse; width: 100%; max-width: 1400px; margin: 1em auto; }\n           th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }\n           th { background-color: #f2f2f2; }\n           tr:nth-child(even) { background-color: #f9f9f9; }\n           .points { text-align: right; }")
var flagVec_6 = flagrt.NewArray(flagKw_style, flagStr_body___font_family__Aria)
var flagStr____ = flagrt.NewString(" - ")
var flagKw_br = flagrt.NewKeyword("br")
var flagVec_7 = flagrt.NewArray(flagKw_br)
var flagStr_yyyy_MM_dd = flagrt.NewString("yyyy-MM-dd")
var flagLong_150 = flagrt.NewLong(150)
var flagKw_tr = flagrt.NewKeyword("tr")
var flagKw_td = flagrt.NewKeyword("td")
var flagKw_a = flagrt.NewKeyword("a")
var flagKw_href = flagrt.NewKeyword("href")
var flagKw_td_points = flagrt.NewKeyword("td.points")
var flagKw_table = flagrt.NewKeyword("table")
var flagMap_3 = flagrt.NewMap()
var flagKw_thead = flagrt.NewKeyword("thead")
var flagKw_th = flagrt.NewKeyword("th")
var flagStr_Race_Name = flagrt.NewString("Race Name")
var flagVec_8 = flagrt.NewArray(flagKw_th, flagStr_Race_Name)
var flagStr_Date = flagrt.NewString("Date")
var flagVec_9 = flagrt.NewArray(flagKw_th, flagStr_Date)
var flagStr_Points = flagrt.NewString("Points")
var flagVec_10 = flagrt.NewArray(flagKw_th, flagStr_Points)
var flagVec_11 = flagrt.NewArray(flagKw_tr, flagVec_8, flagVec_9, flagVec_10)
var flagVec_12 = flagrt.NewArray(flagKw_thead, flagVec_11)
var flagKw_tbody = flagrt.NewKeyword("tbody")
var flagStr_content_races_considered = flagrt.NewString("content/races-considered.html")
var flagKw_lang = flagrt.NewKeyword("lang")
var flagStr_en = flagrt.NewString("en")
var flagMap_4 = flagrt.NewMap(flagKw_lang, flagStr_en)
var flagKw_body = flagrt.NewKeyword("body")
var flagKw_h1 = flagrt.NewKeyword("h1")
var flagKw_p = flagrt.NewKeyword("p")
var flagStr_Generated__ = flagrt.NewString("Generated: ")
var flagStr_____1 = flagrt.NewString(" — ")
var flagStr__races = flagrt.NewString(" races")
var flagKw_div = flagrt.NewKeyword("div")
var flagKw_h2 = flagrt.NewKeyword("h2")
var flagStr_Cup_Races = flagrt.NewString("Cup Races")
var flagVec_13 = flagrt.NewArray(flagKw_h2, flagStr_Cup_Races)
var flagStr_font_size__1_08em_ = flagrt.NewString("font-size: 1.08em;")
var flagKw_gender = flagrt.NewKeyword("gender")
var flagKw_key_fn = flagrt.NewKeyword("key-fn")
var flagKw_value_fn = flagrt.NewKeyword("value-fn")
var flagKw_include_foreign_ = flagrt.NewKeyword("include-foreign?")
var flagKw_min_race_points = flagrt.NewKeyword("min-race-points")
var flagLong_0 = flagrt.NewLong(0)
var flagKw_races_to_count = flagrt.NewKeyword("races-to-count")
var flagKw_display_name = flagrt.NewKeyword("display-name")
var flagStr_All_Countries = flagrt.NewString("All Countries")
var flagMap_5 = flagrt.NewMap(flagKw_include_foreign_, flagrt.NewBool(true), flagKw_min_race_points, flagLong_0, flagKw_races_to_count, flagLong_5, flagKw_display_name, flagStr_All_Countries)
var flagKw_us_only = flagrt.NewKeyword("us-only")
var flagStr_US_Only = flagrt.NewString("US Only")
var flagMap_6 = flagrt.NewMap(flagKw_include_foreign_, flagrt.NewBool(false), flagKw_min_race_points, flagLong_0, flagKw_races_to_count, flagLong_5, flagKw_display_name, flagStr_US_Only)
var flagKw_cup_championship = flagrt.NewKeyword("cup-championship")
var flagLong_3 = flagrt.NewLong(3)
var flagStr_Cup_Championship = flagrt.NewString("Cup Championship")
var flagMap_7 = flagrt.NewMap(flagKw_include_foreign_, flagrt.NewBool(false), flagKw_min_race_points, flagLong_150, flagKw_races_to_count, flagLong_3, flagKw_display_name, flagStr_Cup_Championship)
var flagMap_8 = flagrt.NewMap(flagKw_all, flagMap_5, flagKw_us_only, flagMap_6, flagKw_cup_championship, flagMap_7)
var flagVec_14 = flagrt.NewArray(flagKw_all, flagKw_us_only, flagKw_cup_championship)
var flagKw_tie_ = flagrt.NewKeyword("tie?")
var flagKw_index = flagrt.NewKeyword("index")
var flagKw_color = flagrt.NewKeyword("color")
var flagKw_blue = flagrt.NewKeyword("blue")
var flagKw_hr = flagrt.NewKeyword("hr")
var flagVec_15 = flagrt.NewArray(flagKw_hr)
var flagStr_Points__ = flagrt.NewString("Points: ")
var flagStr_rank_ = flagrt.NewString("rank ")
var flagLong_10 = flagrt.NewLong(10)
var flagStr__athletes = flagrt.NewString(" athletes")
var flagStr_Name = flagrt.NewString("Name")
var flagVec_16 = flagrt.NewArray(flagKw_th, flagStr_Name)
var flagStr_Age = flagrt.NewString("Age")
var flagVec_17 = flagrt.NewArray(flagKw_th, flagStr_Age)
var flagStr_Total_Points = flagrt.NewString("Total Points")
var flagVec_18 = flagrt.NewArray(flagKw_th, flagStr_Total_Points)
var flagLong_11 = flagrt.NewLong(11)
var flagLong_19 = flagrt.NewLong(19)
var flagVec_19 = flagrt.NewArray(flagLong_0, flagLong_19)
var flagLong_20 = flagrt.NewLong(20)
var flagLong_29 = flagrt.NewLong(29)
var flagVec_20 = flagrt.NewArray(flagLong_20, flagLong_29)
var flagLong_30 = flagrt.NewLong(30)
var flagLong_39 = flagrt.NewLong(39)
var flagVec_21 = flagrt.NewArray(flagLong_30, flagLong_39)
var flagLong_40 = flagrt.NewLong(40)
var flagLong_49 = flagrt.NewLong(49)
var flagVec_22 = flagrt.NewArray(flagLong_40, flagLong_49)
var flagLong_50 = flagrt.NewLong(50)
var flagLong_59 = flagrt.NewLong(59)
var flagVec_23 = flagrt.NewArray(flagLong_50, flagLong_59)
var flagLong_60 = flagrt.NewLong(60)
var flagLong_69 = flagrt.NewLong(69)
var flagVec_24 = flagrt.NewArray(flagLong_60, flagLong_69)
var flagLong_70 = flagrt.NewLong(70)
var flagLong_79 = flagrt.NewLong(79)
var flagVec_25 = flagrt.NewArray(flagLong_70, flagLong_79)
var flagLong_80 = flagrt.NewLong(80)
var flagLong_89 = flagrt.NewLong(89)
var flagVec_26 = flagrt.NewArray(flagLong_80, flagLong_89)
var flagLong_90 = flagrt.NewLong(90)
var flagLong_99 = flagrt.NewLong(99)
var flagVec_27 = flagrt.NewArray(flagLong_90, flagLong_99)
var flagLong_100 = flagrt.NewLong(100)
var flagLong_200 = flagrt.NewLong(200)
var flagVec_28 = flagrt.NewArray(flagLong_100, flagLong_200)
var flagVec_29 = flagrt.NewArray(flagVec_19, flagVec_20, flagVec_21, flagVec_22, flagVec_23, flagVec_24, flagVec_25, flagVec_26, flagVec_27, flagVec_28)
var flagStr________ = flagrt.NewString("\n      ")
var flagStr_all = flagrt.NewString("all")
var flagStr_All = flagrt.NewString("All")
var flagStr_content_index_html = flagrt.NewString("content/index.html")
