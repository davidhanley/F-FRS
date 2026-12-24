package prologue

import (
	flagrt "flag-lang/runtime"
)

// Source namespace: prologue
func Inc_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:48:3
		return flagrt.Add(x, flagLong_1)
	}
}
func Inc_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Inc expects exactly 1 arguments")
	}
	return Inc_arity_1(args[0])
}

func Dec_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:51:3
		return flagrt.Sub(x, flagLong_1)
	}
}
func Dec_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Dec expects exactly 1 arguments")
	}
	return Dec_arity_1(args[0])
}

func Close_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:229:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
		var if_result_2 flagrt.Value
		if flagrt.Eq(flagrt.TypeOf(x), flagKw_file) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:230:11
			if_result_2 = flagrt.FnCloseFile(x)
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:229:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
			var if_result_1 flagrt.Value
			if flagrt.Eq(flagrt.TypeOf(x), flagKw_channel) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:231:14
				if_result_1 = flagrt.FnCloseChannel(x)
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:232:5
				if_result_1 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:232:57
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:232:12
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:232:5
					flagrt.Throw(flagrt.NewString(flagrt.Str("close expects a file or channel, got ", flagrt.TypeOf(x))))
					return flagrt.NilValue
				}()
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
			if_result_2 = if_result_1
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
		return if_result_2
	}
}
func Close_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Close expects exactly 1 arguments")
	}
	return Close_arity_1(args[0])
}

func Identity_arity_1(x flagrt.Value) flagrt.Value {
	for {
		return x
	}
}
func Identity_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Identity expects exactly 1 arguments")
	}
	return Identity_arity_1(args[0])
}

func Constantly_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:240:3
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var rest = __rest0
				_ = rest
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:240:16
				return x
			}
		})
	}
}
func Constantly_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Constantly expects exactly 1 arguments")
	}
	return Constantly_arity_1(args[0])
}

func Second_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:243:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:243:3
		return flagrt.First(flagrt.Rest(coll))
	}
}
func Second_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Second expects exactly 1 arguments")
	}
	return Second_arity_1(args[0])
}

func Third_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:246:3
		return flagrt.FnSlowNth(coll, flagLong_2)
	}
}
func Third_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Third expects exactly 1 arguments")
	}
	return Third_arity_1(args[0])
}

func Fourth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:249:3
		return flagrt.FnSlowNth(coll, flagLong_3)
	}
}
func Fourth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Fourth expects exactly 1 arguments")
	}
	return Fourth_arity_1(args[0])
}

func Fifth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:252:3
		return flagrt.FnSlowNth(coll, flagLong_4)
	}
}
func Fifth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Fifth expects exactly 1 arguments")
	}
	return Fifth_arity_1(args[0])
}

func Sixth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:255:3
		return flagrt.FnSlowNth(coll, flagLong_5)
	}
}
func Sixth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Sixth expects exactly 1 arguments")
	}
	return Sixth_arity_1(args[0])
}

func Seventh_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:258:3
		return flagrt.FnSlowNth(coll, flagLong_6)
	}
}
func Seventh_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Seventh expects exactly 1 arguments")
	}
	return Seventh_arity_1(args[0])
}

func Eighth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:261:3
		return flagrt.FnSlowNth(coll, flagLong_7)
	}
}
func Eighth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Eighth expects exactly 1 arguments")
	}
	return Eighth_arity_1(args[0])
}

func Ninth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:264:3
		return flagrt.FnSlowNth(coll, flagLong_8)
	}
}
func Ninth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Ninth expects exactly 1 arguments")
	}
	return Ninth_arity_1(args[0])
}

func Tenth_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:267:3
		return flagrt.FnSlowNth(coll, flagLong_9)
	}
}
func Tenth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Tenth expects exactly 1 arguments")
	}
	return Tenth_arity_1(args[0])
}

func Ffirst_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:270:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:270:3
		return flagrt.First(flagrt.First(coll))
	}
}
func Ffirst_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Ffirst expects exactly 1 arguments")
	}
	return Ffirst_arity_1(args[0])
}

func Nfirst_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:273:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:273:3
		return flagrt.Next(flagrt.First(coll))
	}
}
func Nfirst_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Nfirst expects exactly 1 arguments")
	}
	return Nfirst_arity_1(args[0])
}

func Nnext_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:276:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:276:3
		return flagrt.Next(flagrt.Next(coll))
	}
}
func Nnext_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Nnext expects exactly 1 arguments")
	}
	return Nnext_arity_1(args[0])
}

func Fnnext_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:279:16
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:279:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:279:3
		return flagrt.First(flagrt.Next(flagrt.Next(coll)))
	}
}
func Fnnext_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Fnnext expects exactly 1 arguments")
	}
	return Fnnext_arity_1(args[0])
}

func Val_arity_1(entry flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:282:3
		return Second_arity_1(entry)
	}
}
func Val_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Val expects exactly 1 arguments")
	}
	return Val_arity_1(args[0])
}

func Some_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:285:8
		var if_result_3 bool
		if flagrt.IsNil(x) {
			if_result_3 = false
		} else {
			if_result_3 = true
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
		return flagrt.NewBool(if_result_3)
	}
}
func Some_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Some_q expects exactly 1 arguments")
	}
	return Some_q_arity_1(args[0])
}

func True_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:288:3
		return flagrt.NewBool(flagrt.Eq(x, flagrt.NewBool(true)))
	}
}
func True_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("True_q expects exactly 1 arguments")
	}
	return True_q_arity_1(args[0])
}

func False_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:291:3
		return flagrt.NewBool(flagrt.Eq(x, flagrt.NewBool(false)))
	}
}
func False_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("False_q expects exactly 1 arguments")
	}
	return False_q_arity_1(args[0])
}

func Boolean_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var if_result_4 bool
		if flagrt.IsTruthy(x) {
			if_result_4 = true
		} else {
			if_result_4 = false
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:294:3
		return flagrt.NewBool(if_result_4)
	}
}
func Boolean_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Boolean expects exactly 1 arguments")
	}
	return Boolean_arity_1(args[0])
}

func Number_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var let_result_10 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:297:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:297:7
			var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_int)
			var if_result_9 bool
			if or_tmp {
				if_result_9 = or_tmp
			} else {
				var let_result_8 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:298:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:298:7
					var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_float)
					var if_result_7 bool
					if or_tmp {
						if_result_7 = or_tmp
					} else {
						var let_result_6 bool
						{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:299:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:299:7
							var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_bigint)
							var if_result_5 bool
							if or_tmp {
								if_result_5 = or_tmp
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:300:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:300:7
								if_result_5 = flagrt.Eq(flagrt.TypeOf(x), flagKw_ratio)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
							let_result_6 = if_result_5
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
						if_result_7 = let_result_6
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
					let_result_8 = if_result_7
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
				if_result_9 = let_result_8
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
			let_result_10 = if_result_9
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
		return flagrt.NewBool(let_result_10)
	}
}
func Number_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Number_q expects exactly 1 arguments")
	}
	return Number_q_arity_1(args[0])
}

func Int_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var let_result_12 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:303:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:303:7
			var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_int)
			var if_result_11 bool
			if or_tmp {
				if_result_11 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:304:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:304:7
				if_result_11 = flagrt.Eq(flagrt.TypeOf(x), flagKw_bigint)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_12 = if_result_11
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		return flagrt.NewBool(let_result_12)
	}
}
func Int_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Int_q expects exactly 1 arguments")
	}
	return Int_q_arity_1(args[0])
}

func Float_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:307:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:307:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_float))
	}
}
func Float_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Float_q expects exactly 1 arguments")
	}
	return Float_q_arity_1(args[0])
}

func String_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:310:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:310:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_string))
	}
}
func String_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("String_q expects exactly 1 arguments")
	}
	return String_q_arity_1(args[0])
}

func Symbol_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:313:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:313:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_symbol))
	}
}
func Symbol_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Symbol_q expects exactly 1 arguments")
	}
	return Symbol_q_arity_1(args[0])
}

func Keyword_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:316:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:316:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_keyword))
	}
}
func Keyword_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Keyword_q expects exactly 1 arguments")
	}
	return Keyword_q_arity_1(args[0])
}

func Map_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var let_result_14 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:319:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:319:7
			var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_map)
			var if_result_13 bool
			if or_tmp {
				if_result_13 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:320:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:320:7
				if_result_13 = flagrt.Eq(flagrt.TypeOf(x), flagKw_record)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_14 = if_result_13
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		return flagrt.NewBool(let_result_14)
	}
}
func Map_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Map_q expects exactly 1 arguments")
	}
	return Map_q_arity_1(args[0])
}

func Vector_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:323:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:323:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_vector))
	}
}
func Vector_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Vector_q expects exactly 1 arguments")
	}
	return Vector_q_arity_1(args[0])
}

func Set_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:326:6
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:326:3
		return flagrt.NewBool(flagrt.Eq(flagrt.TypeOf(x), flagKw_set))
	}
}
func Set_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Set_q expects exactly 1 arguments")
	}
	return Set_q_arity_1(args[0])
}

func Sequential_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var let_result_22 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:329:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:329:7
			var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_list)
			var if_result_21 bool
			if or_tmp {
				if_result_21 = or_tmp
			} else {
				var let_result_20 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:330:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:330:7
					var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_array)
					var if_result_19 bool
					if or_tmp {
						if_result_19 = or_tmp
					} else {
						var let_result_18 bool
						{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:331:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:331:7
							var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_vector)
							var if_result_17 bool
							if or_tmp {
								if_result_17 = or_tmp
							} else {
								var let_result_16 bool
								{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:332:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:332:7
									var or_tmp = flagrt.Eq(flagrt.TypeOf(x), flagKw_lazy_list)
									var if_result_15 bool
									if or_tmp {
										if_result_15 = or_tmp
									} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:333:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:333:7
										if_result_15 = flagrt.Eq(flagrt.TypeOf(x), flagKw_range)
									}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
									let_result_16 = if_result_15
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
								if_result_17 = let_result_16
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
							let_result_18 = if_result_17
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
						if_result_19 = let_result_18
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
					let_result_20 = if_result_19
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
				if_result_21 = let_result_20
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
			let_result_22 = if_result_21
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
		return flagrt.NewBool(let_result_22)
	}
}
func Sequential_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Sequential_q expects exactly 1 arguments")
	}
	return Sequential_q_arity_1(args[0])
}

func Coll_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
		var let_result_26 flagrt.Value
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:336:7
			var or_tmp = Sequential_q_arity_1(x)
			var if_result_25 flagrt.Value
			if flagrt.IsTruthy(or_tmp) {
				if_result_25 = or_tmp
			} else {
				var let_result_24 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:337:7
					var or_tmp = Map_q_arity_1(x)
					var if_result_23 flagrt.Value
					if flagrt.IsTruthy(or_tmp) {
						if_result_23 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:338:7
						if_result_23 = Set_q_arity_1(x)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_24 = if_result_23
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				if_result_25 = let_result_24
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
			let_result_26 = if_result_25
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
		return let_result_26
	}
}
func Coll_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Coll_q expects exactly 1 arguments")
	}
	return Coll_q_arity_1(args[0])
}

func Empty_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
		var if_result_34 flagrt.Value
		if flagrt.Eq(flagrt.TypeOf(coll), flagKw_list) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:342:11
			if_result_34 = flagrt.NewList()
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
			var if_result_33 flagrt.Value
			if flagrt.Eq(flagrt.TypeOf(coll), flagKw_array) {
				if_result_33 = flagVec
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
				var if_result_32 flagrt.Value
				if flagrt.Eq(flagrt.TypeOf(coll), flagKw_vector) {
					if_result_32 = flagPipeVec
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
					var if_result_31 flagrt.Value
					if flagrt.Eq(flagrt.TypeOf(coll), flagKw_map) {
						if_result_31 = flagMap
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
						var if_result_30 flagrt.Value
						if flagrt.Eq(flagrt.TypeOf(coll), flagKw_set) {
							if_result_30 = flagSet
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
							var if_result_29 flagrt.Value
							if flagrt.Eq(flagrt.TypeOf(coll), flagKw_lazy_list) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:347:16
								if_result_29 = flagrt.NewList()
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
								var if_result_28 flagrt.Value
								if flagrt.Eq(flagrt.TypeOf(coll), flagKw_range) {
									if_result_28 = flagVec
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:341:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:10
									var if_result_27 flagrt.Value
									if flagrt.Eq(flagrt.TypeOf(coll), flagKw_record) {
										if_result_27 = flagMap
									} else {
										if_result_27 = flagrt.NilValue
									}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
									if_result_28 = if_result_27
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
								if_result_29 = if_result_28
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
							if_result_30 = if_result_29
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
						if_result_31 = if_result_30
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
					if_result_32 = if_result_31
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
				if_result_33 = if_result_32
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
			if_result_34 = if_result_33
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:70:6
		return if_result_34
	}
}
func Empty_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Empty expects exactly 1 arguments")
	}
	return Empty_arity_1(args[0])
}

func Zero_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:353:7
		var if_result_35 flagrt.Value
		if flagrt.IsTruthy(Number_q_arity_1(x)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:354:5
			if_result_35 = flagrt.NewBool(flagrt.Eq(x, flagLong_0))
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:355:5
			if_result_35 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:355:5
				flagrt.Throw(flagrt.NewString("zero? expects a number"))
				return flagrt.NilValue
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:353:3
		return if_result_35
	}
}
func Zero_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Zero_q expects exactly 1 arguments")
	}
	return Zero_q_arity_1(args[0])
}

func Pos_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:358:7
		var if_result_36 flagrt.Value
		if flagrt.IsTruthy(Number_q_arity_1(x)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:359:5
			if_result_36 = flagrt.NewBool(flagrt.Gt(x, flagLong_0))
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:360:5
			if_result_36 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:360:5
				flagrt.Throw(flagrt.NewString("pos? expects a number"))
				return flagrt.NilValue
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:358:3
		return if_result_36
	}
}
func Pos_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Pos_q expects exactly 1 arguments")
	}
	return Pos_q_arity_1(args[0])
}

func Neg_q_arity_1(x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:363:7
		var if_result_37 flagrt.Value
		if flagrt.IsTruthy(Number_q_arity_1(x)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:364:5
			if_result_37 = flagrt.NewBool(flagrt.Lt(x, flagLong_0))
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:365:5
			if_result_37 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:365:5
				flagrt.Throw(flagrt.NewString("neg? expects a number"))
				return flagrt.NilValue
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:363:3
		return if_result_37
	}
}
func Neg_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Neg_q expects exactly 1 arguments")
	}
	return Neg_q_arity_1(args[0])
}

func Even_q_arity_1(n flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:368:7
		var if_result_38 flagrt.Value
		if flagrt.IsTruthy(Int_q_arity_1(n)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:369:12
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:369:5
			if_result_38 = Zero_q_arity_1(flagrt.Mod(n, flagLong_2))
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:370:5
			if_result_38 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:370:5
				flagrt.Throw(flagrt.NewString("even? expects an integer"))
				return flagrt.NilValue
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:368:3
		return if_result_38
	}
}
func Even_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Even_q expects exactly 1 arguments")
	}
	return Even_q_arity_1(args[0])
}

func Odd_q_arity_1(n flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:373:7
		var if_result_40 flagrt.Value
		if flagrt.IsTruthy(Int_q_arity_1(n)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:374:10
			var if_result_39 bool
			if flagrt.IsTruthy(Even_q_arity_1(n)) {
				if_result_39 = false
			} else {
				if_result_39 = true
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
			if_result_40 = flagrt.NewBool(if_result_39)
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:375:5
			if_result_40 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:375:5
				flagrt.Throw(flagrt.NewString("odd? expects an integer"))
				return flagrt.NilValue
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:373:3
		return if_result_40
	}
}
func Odd_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Odd_q expects exactly 1 arguments")
	}
	return Odd_q_arity_1(args[0])
}

func Not_empty_q_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:378:8
		var if_result_41 bool
		if flagrt.IsEmpty(coll) {
			if_result_41 = false
		} else {
			if_result_41 = true
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
		return flagrt.NewBool(if_result_41)
	}
}
func Not_empty_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Not_empty_q expects exactly 1 arguments")
	}
	return Not_empty_q_arity_1(args[0])
}

func Not_any_q_arity_2(pred flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:381:8
		var if_result_42 bool
		if flagrt.IsTruthy(flagrt.Some(pred, coll)) {
			if_result_42 = false
		} else {
			if_result_42 = true
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
		return flagrt.NewBool(if_result_42)
	}
}
func Not_any_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Not_any_q expects exactly 2 arguments")
	}
	return Not_any_q_arity_2(args[0], args[1])
}

func Update_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 3 {
		panic("Update expects at least 3 arguments")
	}
	m := args[0]
	k := args[1]
	f := args[2]
	var __rest0 = flagrt.NewArray(args[3:]...)
	for {
		_ = __rest0
		var extra = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:384:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:384:14
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:384:3
		return flagrt.Assoc(m, k, flagrt.Apply(f, flagrt.Get(m, k), extra))
	}
}

func Get_in_arity_2(m flagrt.Value, ks flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:387:3
		return flagrt.Reduce(flagrt.NewFunction(flagrt.FnGet), m, ks)
	}
}
func Get_in_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Get_in expects exactly 2 arguments")
	}
	return Get_in_arity_2(args[0], args[1])
}

func Update_in_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 3 {
		panic("Update_in expects at least 3 arguments")
	}
	m := args[0]
	ks := args[1]
	f := args[2]
	var __rest0 = flagrt.NewArray(args[3:]...)
	for {
		_ = __rest0
		var extra = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:390:7
		var if_result_46 flagrt.Value
		if flagrt.IsTruthy(flagrt.Seq(ks)) {
			var let_result_45 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:391:13
				var k = flagrt.First(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:392:19
				var rest_ks = flagrt.Rest(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:393:20
				var if_result_43 flagrt.Value
				if flagrt.IsNil(m) {
					if_result_43 = flagMap
				} else {
					if_result_43 = m
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:393:16
				var base = if_result_43
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:394:11
				var if_result_44 flagrt.Value
				if flagrt.IsTruthy(flagrt.Seq(rest_ks)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:395:40
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:395:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:395:9
					if_result_44 = flagrt.Assoc(base, k, flagrt.Apply(flagrt.NewFunction(Update_in_variadic), flagrt.Get(base, k), rest_ks, f, extra))
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:396:32
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:396:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:396:9
					if_result_44 = flagrt.Assoc(base, k, flagrt.Apply(f, flagrt.Get(base, k), extra))
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:394:7
				let_result_45 = if_result_44
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:391:5
			if_result_46 = let_result_45
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:397:5
			if_result_46 = flagrt.Apply(f, m, extra)
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:390:3
		return if_result_46
	}
}

func Assoc_in_arity_3(m flagrt.Value, ks flagrt.Value, v flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:400:7
		var if_result_50 flagrt.Value
		if flagrt.IsTruthy(flagrt.Seq(ks)) {
			var let_result_49 flagrt.Value
			{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:401:13
				var k = flagrt.First(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:402:19
				var rest_ks = flagrt.Rest(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:403:20
				var if_result_47 flagrt.Value
				if flagrt.IsNil(m) {
					if_result_47 = flagMap
				} else {
					if_result_47 = m
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:403:16
				var base = if_result_47
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:404:11
				var if_result_48 flagrt.Value
				if flagrt.IsTruthy(flagrt.Seq(rest_ks)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:405:33
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:405:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:405:9
					if_result_48 = flagrt.Assoc(base, k, Assoc_in_arity_3(flagrt.Get(base, k), rest_ks, v))
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:406:9
					if_result_48 = flagrt.Assoc(base, k, v)
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:404:7
				let_result_49 = if_result_48
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:401:5
			if_result_50 = let_result_49
		} else {
			if_result_50 = m
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:400:3
		return if_result_50
	}
}
func Assoc_in_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 3 {
		panic("Assoc_in expects exactly 3 arguments")
	}
	return Assoc_in_arity_3(args[0], args[1], args[2])
}

func Dissoc_in_arity_2(m flagrt.Value, ks flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:410:7
		var if_result_58 flagrt.Value
		if flagrt.IsNil(m) {
			if_result_58 = flagrt.NilValue
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:412:9
			var if_result_57 flagrt.Value
			if flagrt.IsTruthy(flagrt.Seq(ks)) {
				var let_result_56 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:413:15
					var k = flagrt.First(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:414:21
					var rest_ks = flagrt.Rest(ks)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:415:13
					var if_result_55 flagrt.Value
					if flagrt.IsTruthy(flagrt.Seq(rest_ks)) {
						var let_result_54 flagrt.Value
						{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:416:33
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:416:22
							var next = Dissoc_in_arity_2(flagrt.Get(m, k), rest_ks)
							var let_result_52 bool
							{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:417:21
								var or_tmp = flagrt.IsNil(next)
								var if_result_51 bool
								if or_tmp {
									if_result_51 = or_tmp
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:417:33
									if_result_51 = flagrt.IsEmpty(next)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
								let_result_52 = if_result_51
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
							var if_result_53 flagrt.Value
							if let_result_52 {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:418:15
								if_result_53 = flagrt.MapDissoc(m, k)
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:419:15
								if_result_53 = flagrt.Assoc(m, k, next)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:417:13
							let_result_54 = if_result_53
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:416:11
						if_result_55 = let_result_54
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:420:11
						if_result_55 = flagrt.MapDissoc(m, k)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:415:9
					let_result_56 = if_result_55
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:413:7
				if_result_57 = let_result_56
			} else {
				if_result_57 = m
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:412:5
			if_result_58 = if_result_57
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:410:3
		return if_result_58
	}
}
func Dissoc_in_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Dissoc_in expects exactly 2 arguments")
	}
	return Dissoc_in_arity_2(args[0], args[1])
}

func Partial_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 1 {
		panic("Partial expects at least 1 arguments")
	}
	f := args[0]
	var __rest0 = flagrt.NewArray(args[1:]...)
	for {
		_ = __rest0
		var bound = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:424:3
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var more = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:425:14
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:425:5
				return flagrt.Apply(f, flagrt.Concat(bound, more))
			}
		})
	}
}

func Complement_arity_1(f flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:428:3
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:429:10
				var if_result_59 bool
				if flagrt.IsTruthy(flagrt.Apply(f, xs)) {
					if_result_59 = false
				} else {
					if_result_59 = true
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
				return flagrt.NewBool(if_result_59)
			}
		})
	}
}
func Complement_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Complement expects exactly 1 arguments")
	}
	return Complement_arity_1(args[0])
}

func Fnil_arity_2(f flagrt.Value, x flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:433:4
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:434:10
				var if_result_61 flagrt.Value
				if flagrt.IsEmpty(xs) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:435:8
					if_result_61 = flagrt.Call(f)
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:27
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:21
					var if_result_60 flagrt.Value
					if flagrt.IsNil(flagrt.First(xs)) {
						if_result_60 = x
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:41
						if_result_60 = flagrt.First(xs)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:53
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:436:8
					if_result_61 = flagrt.Apply(f, if_result_60, flagrt.Rest(xs))
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:434:6
				return if_result_61
			}
		})
	}
}
func Fnil_arity_3(f flagrt.Value, x flagrt.Value, y flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:438:4
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
				var let_result_67 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:439:14
					var n = flagrt.NewLong(int64(flagrt.Count(xs)))
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:440:12
					var if_result_66 flagrt.Value
					if flagrt.Eq(n, flagLong_0) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:441:10
						if_result_66 = flagrt.Call(f)
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:442:14
						var if_result_65 flagrt.Value
						if flagrt.Eq(n, flagLong_1) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:443:25
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:443:19
							var if_result_62 flagrt.Value
							if flagrt.IsNil(flagrt.First(xs)) {
								if_result_62 = x
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:443:39
								if_result_62 = flagrt.First(xs)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:443:15
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:443:12
							if_result_65 = flagrt.Call(f, if_result_62)
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:445:29
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:445:23
							var if_result_63 flagrt.Value
							if flagrt.IsNil(flagrt.First(xs)) {
								if_result_63 = x
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:445:43
								if_result_63 = flagrt.First(xs)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:445:19
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:446:29
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:446:23
							var if_result_64 flagrt.Value
							if flagrt.IsNil(Second_arity_1(xs)) {
								if_result_64 = y
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:446:44
								if_result_64 = Second_arity_1(xs)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:446:19
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:447:19
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:444:12
							if_result_65 = flagrt.Apply(f, if_result_63, if_result_64, flagrt.Drop(flagLong_2, xs))
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:442:10
						if_result_66 = if_result_65
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:440:8
					let_result_67 = if_result_66
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:439:6
				return let_result_67
			}
		})
	}
}
func Fnil_arity_4(f flagrt.Value, x flagrt.Value, y flagrt.Value, z flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:449:4
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
				var let_result_77 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:450:14
					var n = flagrt.NewLong(int64(flagrt.Count(xs)))
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:451:12
					var if_result_76 flagrt.Value
					if flagrt.Eq(n, flagLong_0) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:452:10
						if_result_76 = flagrt.Call(f)
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:453:14
						var if_result_75 flagrt.Value
						if flagrt.Eq(n, flagLong_1) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:454:25
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:454:19
							var if_result_68 flagrt.Value
							if flagrt.IsNil(flagrt.First(xs)) {
								if_result_68 = x
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:454:39
								if_result_68 = flagrt.First(xs)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:454:15
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:454:12
							if_result_75 = flagrt.Call(f, if_result_68)
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:455:16
							var if_result_74 flagrt.Value
							if flagrt.Eq(n, flagLong_2) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:456:27
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:456:21
								var if_result_69 flagrt.Value
								if flagrt.IsNil(flagrt.First(xs)) {
									if_result_69 = x
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:456:41
									if_result_69 = flagrt.First(xs)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:456:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:457:27
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:457:21
								var if_result_70 flagrt.Value
								if flagrt.IsNil(Second_arity_1(xs)) {
									if_result_70 = y
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:457:42
									if_result_70 = Second_arity_1(xs)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:457:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:456:14
								if_result_74 = flagrt.Call(f, if_result_69, if_result_70)
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:459:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:459:25
								var if_result_71 flagrt.Value
								if flagrt.IsNil(flagrt.First(xs)) {
									if_result_71 = x
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:459:45
									if_result_71 = flagrt.First(xs)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:459:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:460:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:460:25
								var if_result_72 flagrt.Value
								if flagrt.IsNil(Second_arity_1(xs)) {
									if_result_72 = y
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:460:46
									if_result_72 = Second_arity_1(xs)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:460:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:461:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:461:25
								var if_result_73 flagrt.Value
								if flagrt.IsNil(flagrt.Nth(xs, flagLong_2)) {
									if_result_73 = z
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:461:45
									if_result_73 = flagrt.Nth(xs, flagLong_2)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:461:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:462:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:458:14
								if_result_74 = flagrt.Apply(f, if_result_71, if_result_72, if_result_73, flagrt.Drop(flagLong_3, xs))
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:455:12
							if_result_75 = if_result_74
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:453:10
						if_result_76 = if_result_75
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:451:8
					let_result_77 = if_result_76
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:450:6
				return let_result_77
			}
		})
	}
}
func Fnil_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) == 2 {
		return Fnil_arity_2(args[0], args[1])
	}
	if len(args) == 3 {
		return Fnil_arity_3(args[0], args[1], args[2])
	}
	if len(args) == 4 {
		return Fnil_arity_4(args[0], args[1], args[2], args[3])
	}
	panic("fnil expects 2, 3, or 4 arguments")
}

func Comp_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 0 {
		panic("Comp expects at least 0 arguments")
	}
	var __rest0 = flagrt.NewArray(args[0:]...)
	for {
		_ = __rest0
		var fs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:465:7
		var if_result_79 flagrt.Value
		if flagrt.IsEmpty(fs) {
			if_result_79 = Identity
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:467:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:467:9
			var if_result_78 flagrt.Value
			if flagrt.IsEmpty(flagrt.Rest(fs)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:468:7
				if_result_78 = flagrt.First(fs)
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:469:15
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:469:7
				if_result_78 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 2 {
						panic("fn expects exactly 2 arguments")
					}
					a := args[0]
					b := args[1]
					for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:470:17
						return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
							if len(args) < 0 {
								panic("fn expects at least 0 arguments")
							}
							var __rest0 = flagrt.NewArray(args[0:]...)
							for {
								_ = __rest0
								var xs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:471:22
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:471:19
								return flagrt.Call(a, flagrt.Apply(b, xs))
							}
						})
					}
				}), fs)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:467:5
			if_result_79 = if_result_78
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:465:3
		return if_result_79
	}
}

func Iterate_arity_2(f flagrt.Value, x flagrt.Value) flagrt.Value {
	for {
		var let_result_81 flagrt.Value
		{
			var __bind0 = x
			var v = __bind0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:476:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:480:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:476:5
			let_result_81 = flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				_n := args[0]
				for {
					_ = _n
					var let_result_80 flagrt.Value
					{
						var cur = v
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:478:14
						_ = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:478:25
							v = flagrt.Call(f, cur)
							return v
						}()
						let_result_80 = cur
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:477:12
					return let_result_80
				}
			}), flagrt.Repeat(flagLong_0))
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:475:3
		return let_result_81
	}
}
func Iterate_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Iterate expects exactly 2 arguments")
	}
	return Iterate_arity_2(args[0], args[1])
}

func Repeatedly_arity_1(f flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:484:9
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:484:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:484:4
		return flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 1 {
				panic("fn expects exactly 1 arguments")
			}
			_n := args[0]
			for {
				_ = _n
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:484:18
				return flagrt.Call(f)
			}
		}), flagrt.Repeat(flagLong_0))
	}
}
func Repeatedly_arity_2(n flagrt.Value, f flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:486:12
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:486:4
		return flagrt.Take(n, Repeatedly_arity_1(f))
	}
}
func Repeatedly_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) == 1 {
		return Repeatedly_arity_1(args[0])
	}
	if len(args) == 2 {
		return Repeatedly_arity_2(args[0], args[1])
	}
	panic("repeatedly expects 1 or 2 arguments")
}

func Drop_while_arity_2(pred flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:489:3
		return func() flagrt.Value {
			var xs = coll
			for {
				var let_result_83 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:490:13
					var or_tmp = flagrt.IsNil(xs)
					var if_result_82 bool
					if or_tmp {
						if_result_82 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:490:23
						if_result_82 = flagrt.IsEmpty(xs)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_83 = if_result_82
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				var if_result_86 flagrt.Value
				if let_result_83 {
					if_result_86 = xs
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:492:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:492:11
					var if_result_85 flagrt.Value
					if flagrt.IsTruthy(flagrt.Call(pred, flagrt.First(xs))) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:493:16
						var recur_84 = flagrt.Rest(xs)
						xs = recur_84
						continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:493:9
						if_result_85 = flagrt.NilValue
					} else {
						if_result_85 = xs
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:492:7
					if_result_86 = if_result_85
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:490:5
				return if_result_86
			}
		}()
	}
}
func Drop_while_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Drop_while expects exactly 2 arguments")
	}
	return Drop_while_arity_2(args[0], args[1])
}

func Take_last_arity_2(n flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
		var let_result_91 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:497:11
			var or_tmp = flagrt.IsNil(coll)
			var if_result_90 bool
			if or_tmp {
				if_result_90 = or_tmp
			} else {
				var let_result_89 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:497:23
					var or_tmp = flagrt.IsEmpty(coll)
					var if_result_88 bool
					if or_tmp {
						if_result_88 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:497:42
						var if_result_87 bool
						if flagrt.IsTruthy(Pos_q_arity_1(n)) {
							if_result_87 = false
						} else {
							if_result_87 = true
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
						if_result_88 = if_result_87
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_89 = if_result_88
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				if_result_90 = let_result_89
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
			let_result_91 = if_result_90
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
		var if_result_97 flagrt.Value
		if let_result_91 {
			if_result_97 = flagrt.NilValue
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:499:5
			if_result_97 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:499:24
				var s = coll
				var lead = flagrt.Drop(n, coll)
				for {
					var let_result_93 bool
					{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:500:15
						var or_tmp = flagrt.IsNil(lead)
						var if_result_92 bool
						if or_tmp {
							if_result_92 = or_tmp
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:500:27
							if_result_92 = flagrt.IsEmpty(lead)
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
						let_result_93 = if_result_92
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
					var if_result_96 flagrt.Value
					if let_result_93 {
						if_result_96 = s
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:502:16
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:502:25
						var recur_94 = flagrt.Next(s)
						var recur_95 = flagrt.Next(lead)
						s = recur_94
						lead = recur_95
						continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:502:9
						if_result_96 = flagrt.NilValue
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:500:7
					return if_result_96
				}
			}()
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:497:3
		return if_result_97
	}
}
func Take_last_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Take_last expects exactly 2 arguments")
	}
	return Take_last_arity_2(args[0], args[1])
}

func Drop_last_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:505:11
		return Drop_last_arity_2(flagLong_1, coll)
	}
}
func Drop_last_arity_2(n flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:507:8
		var if_result_100 flagrt.Value
		if flagrt.IsNil(coll) {
			if_result_100 = flagVec
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:509:15
			var if_result_98 bool
			if flagrt.IsTruthy(Pos_q_arity_1(n)) {
				if_result_98 = false
			} else {
				if_result_98 = true
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
			var if_result_99 flagrt.Value
			if if_result_98 {
				if_result_99 = coll
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:511:13
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:511:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:511:8
				if_result_99 = flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 2 {
						panic("fn expects exactly 2 arguments")
					}
					x := args[0]
					_ = args[1]
					for {
						return x
					}
				}), coll, flagrt.Drop(n, coll))
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:509:6
			if_result_100 = if_result_99
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:507:4
		return if_result_100
	}
}
func Drop_last_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) == 1 {
		return Drop_last_arity_1(args[0])
	}
	if len(args) == 2 {
		return Drop_last_arity_2(args[0], args[1])
	}
	panic("drop-last expects 1 or 2 arguments")
}

func Take_nth_arity_2(n flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
		var let_result_102 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:514:11
			var or_tmp = flagrt.IsNil(coll)
			var if_result_101 bool
			if or_tmp {
				if_result_101 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:514:23
				if_result_101 = flagrt.IsEmpty(coll)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_102 = if_result_101
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		var if_result_110 flagrt.Value
		if let_result_102 {
			if_result_110 = flagVec
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:516:14
			var if_result_103 bool
			if flagrt.IsTruthy(Pos_q_arity_1(n)) {
				if_result_103 = false
			} else {
				if_result_103 = true
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:235:3
			var if_result_109 flagrt.Value
			if if_result_103 {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:517:15
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:517:7
				if_result_109 = flagrt.Repeat(flagrt.First(coll))
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:518:7
				if_result_109 = func() flagrt.Value {
					var xs = coll
					var acc = flagVec
					for {
						var let_result_105 bool
						{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:519:17
							var or_tmp = flagrt.IsNil(xs)
							var if_result_104 bool
							if or_tmp {
								if_result_104 = or_tmp
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:519:27
								if_result_104 = flagrt.IsEmpty(xs)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
							let_result_105 = if_result_104
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
						var if_result_108 flagrt.Value
						if let_result_105 {
							if_result_108 = acc
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:521:18
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:521:40
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:521:30
							var recur_106 = flagrt.Drop(n, xs)
							var recur_107 = flagrt.Conj(acc, flagrt.First(xs))
							xs = recur_106
							acc = recur_107
							continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:521:11
							if_result_108 = flagrt.NilValue
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:519:9
						return if_result_108
					}
				}()
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:516:5
			if_result_110 = if_result_109
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:514:3
		return if_result_110
	}
}
func Take_nth_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Take_nth expects exactly 2 arguments")
	}
	return Take_nth_arity_2(args[0], args[1])
}

func Split_at_arity_2(n flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:524:4
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:524:18
		return flagrt.NewArray(flagrt.Take(n, coll), flagrt.Drop(n, coll))
	}
}
func Split_at_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Split_at expects exactly 2 arguments")
	}
	return Split_at_arity_2(args[0], args[1])
}

func Split_with_arity_2(pred flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:527:3
		return func() flagrt.Value {
			var xs = coll
			var acc = flagVec
			for {
				var let_result_112 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:528:13
					var or_tmp = flagrt.IsNil(xs)
					var if_result_111 bool
					if or_tmp {
						if_result_111 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:528:23
						if_result_111 = flagrt.IsEmpty(xs)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_112 = if_result_111
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				var if_result_116 flagrt.Value
				if let_result_112 {
					if_result_116 = flagrt.NewArray(acc, xs)
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:530:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:530:11
					var if_result_115 flagrt.Value
					if flagrt.IsTruthy(flagrt.Call(pred, flagrt.First(xs))) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:531:16
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:531:36
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:531:26
						var recur_113 = flagrt.Rest(xs)
						var recur_114 = flagrt.Conj(acc, flagrt.First(xs))
						xs = recur_113
						acc = recur_114
						continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:531:9
						if_result_115 = flagrt.NilValue
					} else {
						if_result_115 = flagrt.NewArray(acc, xs)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:530:7
					if_result_116 = if_result_115
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:528:5
				return if_result_116
			}
		}()
	}
}
func Split_with_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Split_with expects exactly 2 arguments")
	}
	return Split_with_arity_2(args[0], args[1])
}

func Cycle_arity_1(coll flagrt.Value) flagrt.Value {
	for {
		var let_result_118 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:535:11
			var or_tmp = flagrt.IsNil(coll)
			var if_result_117 bool
			if or_tmp {
				if_result_117 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:535:23
				if_result_117 = flagrt.IsEmpty(coll)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_118 = if_result_117
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		var if_result_123 flagrt.Value
		if let_result_118 {
			if_result_123 = flagVec
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:538:19
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:538:10
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:537:5
			if_result_123 = flagrt.Map(flagrt.NewFunction(flagrt.FnFirst), Iterate_arity_2(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
				if len(args) != 1 {
					panic("fn expects exactly 1 arguments")
				}
				xs := args[0]
				for {
					var let_result_122 flagrt.Value
					{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:539:31
						var nxt = flagrt.Rest(xs)
						var let_result_120 bool
						{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:540:31
							var or_tmp = flagrt.IsNil(nxt)
							var if_result_119 bool
							if or_tmp {
								if_result_119 = or_tmp
							} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:540:42
								if_result_119 = flagrt.IsEmpty(nxt)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
							let_result_120 = if_result_119
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
						var if_result_121 flagrt.Value
						if let_result_120 {
							if_result_121 = coll
						} else {
							if_result_121 = nxt
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:540:23
						let_result_122 = if_result_121
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:539:21
					return let_result_122
				}
			}), coll))
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:535:3
		return if_result_123
	}
}
func Cycle_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Cycle expects exactly 1 arguments")
	}
	return Cycle_arity_1(args[0])
}

func Reductions_arity_2(f flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
		var let_result_125 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:547:12
			var or_tmp = flagrt.IsNil(coll)
			var if_result_124 bool
			if or_tmp {
				if_result_124 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:547:24
				if_result_124 = flagrt.IsEmpty(coll)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_125 = if_result_124
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		var if_result_126 flagrt.Value
		if let_result_125 {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:548:7
			if_result_126 = flagrt.NewArray(flagrt.Call(f))
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:549:20
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:549:33
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:549:6
			if_result_126 = Reductions_arity_3(f, flagrt.First(coll), flagrt.Rest(coll))
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:547:4
		return if_result_126
	}
}
func Reductions_arity_3(f flagrt.Value, init flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
		var let_result_128 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:551:12
			var or_tmp = flagrt.IsNil(coll)
			var if_result_127 bool
			if or_tmp {
				if_result_127 = or_tmp
			} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:551:24
				if_result_127 = flagrt.IsEmpty(coll)
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
			let_result_128 = if_result_127
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
		var if_result_130 flagrt.Value
		if let_result_128 {
			if_result_130 = flagrt.NewArray(init)
		} else {
			var let_result_129 flagrt.Value
			{
				var __bind0 = init
				var acc = __bind0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:555:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:555:16
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:554:8
				let_result_129 = flagrt.Concat(flagrt.NewArray(init), flagrt.Map(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 1 {
						panic("fn expects exactly 1 arguments")
					}
					x := args[0]
					for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:557:25
						_ = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:557:38
							acc = flagrt.Call(f, acc, x)
							return acc
						}()
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:556:23
						return acc
					}
				}), coll))
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:553:6
			if_result_130 = let_result_129
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:551:4
		return if_result_130
	}
}
func Reductions_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) == 2 {
		return Reductions_arity_2(args[0], args[1])
	}
	if len(args) == 3 {
		return Reductions_arity_3(args[0], args[1], args[2])
	}
	panic("reductions expects 2 or 3 arguments")
}

func Frequencies_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:562:11
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:562:3
		return flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 2 {
				panic("fn expects exactly 2 arguments")
			}
			acc := args[0]
			x := args[1]
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:563:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:563:26
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:563:13
				return flagrt.Assoc(acc, x, flagrt.Inc(flagrt.Get(acc, x, flagLong_0)))
			}
		}), flagMap, coll)
	}
}
func Frequencies_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Frequencies expects exactly 1 arguments")
	}
	return Frequencies_arity_1(args[0])
}

func Butlast_arity_1(coll flagrt.Value) flagrt.Value {
	for {
		var let_result_134 bool
		{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:568:11
			var or_tmp = flagrt.IsNil(coll)
			var if_result_133 bool
			if or_tmp {
				if_result_133 = or_tmp
			} else {
				var let_result_132 bool
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:568:23
					var or_tmp = flagrt.IsEmpty(coll)
					var if_result_131 bool
					if or_tmp {
						if_result_131 = or_tmp
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:568:45
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:568:37
						if_result_131 = flagrt.IsEmpty(flagrt.Rest(coll))
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_132 = if_result_131
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				if_result_133 = let_result_132
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:34:8
			let_result_134 = if_result_133
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:33:6
		var if_result_135 flagrt.Value
		if let_result_134 {
			if_result_135 = flagrt.NilValue
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:570:5
			if_result_135 = Drop_last_arity_1(coll)
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:568:3
		return if_result_135
	}
}
func Butlast_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		panic("Butlast expects exactly 1 arguments")
	}
	return Butlast_arity_1(args[0])
}

func Reduce_kv_arity_3(f flagrt.Value, init flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:573:7
		var if_result_140 flagrt.Value
		if flagrt.IsNil(coll) {
			if_result_140 = init
		} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:575:9
			var if_result_139 flagrt.Value
			if flagrt.IsTruthy(Map_q_arity_1(coll)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:576:15
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:576:7
				if_result_139 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
					if len(args) != 2 {
						panic("fn expects exactly 2 arguments")
					}
					acc := args[0]
					pair := args[1]
					for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:576:37
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:576:50
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:576:30
						return flagrt.Call(f, acc, flagrt.First(pair), Val_arity_1(pair))
					}
				}), init, coll)
			} else {
				var let_result_137 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:577:18
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:577:15
					var or_tmp = flagrt.Eq(flagrt.TypeOf(coll), flagKw_array)
					var if_result_136 flagrt.Value
					if or_tmp {
						if_result_136 = flagrt.NewBool(or_tmp)
					} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:577:41
						if_result_136 = Vector_q_arity_1(coll)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:31:8
					let_result_137 = if_result_136
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:30:6
				var if_result_138 flagrt.Value
				if flagrt.IsTruthy(let_result_137) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:65
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:58
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:9
					if_result_138 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 2 {
							panic("fn expects exactly 2 arguments")
						}
						acc := args[0]
						i := args[1]
						for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:38
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:578:29
							return flagrt.Call(f, acc, i, flagrt.Nth(coll, i))
						}
					}), init, flagrt.Range(flagrt.NewLong(int64(flagrt.Count(coll)))))
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:579:9
					if_result_138 = func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:579:9
						flagrt.Throw(flagrt.NewString("reduce-kv expects a map, array, or vector"))
						return flagrt.NilValue
					}()
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:577:7
				if_result_139 = if_result_138
			}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:575:5
			if_result_140 = if_result_139
		}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:573:3
		return if_result_140
	}
}
func Reduce_kv_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 3 {
		panic("Reduce_kv expects exactly 3 arguments")
	}
	return Reduce_kv_arity_3(args[0], args[1], args[2])
}

func Every_q_arity_2(pred flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:582:3
		return func() flagrt.Value {
			var xs = coll
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:583:9
				var if_result_143 flagrt.Value
				if flagrt.IsTruthy(flagrt.Seq(xs)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:584:17
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:584:11
					var if_result_142 flagrt.Value
					if flagrt.IsTruthy(flagrt.Call(pred, flagrt.First(xs))) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:585:16
						var recur_141 = flagrt.Rest(xs)
						xs = recur_141
						continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:585:9
						if_result_142 = flagrt.NilValue
					} else {
						if_result_142 = flagrt.NewBool(false)
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:584:7
					if_result_143 = if_result_142
				} else {
					if_result_143 = flagrt.NewBool(true)
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:583:5
				return if_result_143
			}
		}()
	}
}
func Every_q_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Every_q expects exactly 2 arguments")
	}
	return Every_q_arity_2(args[0], args[1])
}

func Every_pred_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 1 {
		panic("Every_pred expects at least 1 arguments")
	}
	p := args[0]
	var __rest0 = flagrt.NewArray(args[1:]...)
	for {
		_ = __rest0
		var more = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:590:3
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:591:5
				return func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:591:15
					var ps = flagrt.Cons(p, more)
					for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:592:11
						var if_result_146 flagrt.Value
						if flagrt.IsEmpty(ps) {
							if_result_146 = flagrt.NewBool(true)
						} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:594:21
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:594:13
							var if_result_145 flagrt.Value
							if flagrt.IsTruthy(Every_q_arity_2(flagrt.First(ps), xs)) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:595:18
								var recur_144 = flagrt.Rest(ps)
								ps = recur_144
								continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:595:11
								if_result_145 = flagrt.NilValue
							} else {
								if_result_145 = flagrt.NewBool(false)
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:594:9
							if_result_146 = if_result_145
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:592:7
						return if_result_146
					}
				}()
			}
		})
	}
}

func Some_fn_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 1 {
		panic("Some_fn expects at least 1 arguments")
	}
	p := args[0]
	var __rest0 = flagrt.NewArray(args[1:]...)
	for {
		_ = __rest0
		var more = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:599:3
		return flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) < 0 {
				panic("fn expects at least 0 arguments")
			}
			var __rest0 = flagrt.NewArray(args[0:]...)
			for {
				_ = __rest0
				var xs = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:600:5
				return func() flagrt.Value {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:600:15
					var ps = flagrt.Cons(p, more)
					for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:601:11
						var if_result_150 flagrt.Value
						if flagrt.IsEmpty(ps) {
							if_result_150 = flagrt.NilValue
						} else {
							var let_result_149 flagrt.Value
							{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:603:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:603:17
								var r = flagrt.Some(flagrt.First(ps), xs)
								var if_result_148 flagrt.Value
								if flagrt.IsTruthy(r) {
									if_result_148 = r
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:606:20
									var recur_147 = flagrt.Rest(ps)
									ps = recur_147
									continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:606:13
									if_result_148 = flagrt.NilValue
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:604:11
								let_result_149 = if_result_148
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:603:9
							if_result_150 = let_result_149
						}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:601:7
						return if_result_150
					}
				}()
			}
		})
	}
}

func Max_key_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 2 {
		panic("Max_key expects at least 2 arguments")
	}
	kfn := args[0]
	x := args[1]
	var __rest0 = flagrt.NewArray(args[2:]...)
	for {
		_ = __rest0
		var more = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:609:11
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:609:3
		return flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 2 {
				panic("fn expects exactly 2 arguments")
			}
			best := args[0]
			cand := args[1]
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:610:20
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:610:31
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:610:17
				var if_result_151 flagrt.Value
				if flagrt.Gt(flagrt.Call(kfn, cand), flagrt.Call(kfn, best)) {
					if_result_151 = cand
				} else {
					if_result_151 = best
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:610:13
				return if_result_151
			}
		}), x, more)
	}
}

func Zipmap_arity_2(ks flagrt.Value, vs flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:617:3
		return func() flagrt.Value {
			var ks = ks
			var vs = vs
			var out = flagMap
			for {
				var let_result_153 flagrt.Value
				{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:618:14
					var and_tmp = flagrt.Seq(ks)
					var if_result_152 flagrt.Value
					if flagrt.IsTruthy(and_tmp) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:618:23
						if_result_152 = flagrt.Seq(vs)
					} else {
						if_result_152 = and_tmp
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:42:8
					let_result_153 = if_result_152
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:41:6
				var if_result_157 flagrt.Value
				if flagrt.IsTruthy(let_result_153) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:14
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:24
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:45
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:56
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:34
					var recur_154 = flagrt.Rest(ks)
					var recur_155 = flagrt.Rest(vs)
					var recur_156 = flagrt.Assoc(out, flagrt.First(ks), flagrt.First(vs))
					ks = recur_154
					vs = recur_155
					out = recur_156
					continue
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:619:7
					if_result_157 = flagrt.NilValue
				} else {
					if_result_157 = out
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:618:5
				return if_result_157
			}
		}()
	}
}
func Zipmap_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Zipmap expects exactly 2 arguments")
	}
	return Zipmap_arity_2(args[0], args[1])
}

func Select_keys_arity_2(m flagrt.Value, ks flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:623:11
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:623:3
		return flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 2 {
				panic("fn expects exactly 2 arguments")
			}
			acc := args[0]
			k := args[1]
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:624:17
				var if_result_158 flagrt.Value
				if flagrt.Contains(m, k) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:625:28
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:625:15
					if_result_158 = flagrt.Assoc(acc, k, flagrt.Get(m, k))
				} else {
					if_result_158 = acc
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:624:13
				return if_result_158
			}
		}), flagMap, ks)
	}
}
func Select_keys_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		panic("Select_keys expects exactly 2 arguments")
	}
	return Select_keys_arity_2(args[0], args[1])
}

func Merge_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 0 {
		panic("Merge expects at least 0 arguments")
	}
	var __rest0 = flagrt.NewArray(args[0:]...)
	for {
		_ = __rest0
		var maps = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:631:11
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:631:3
		return flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 2 {
				panic("fn expects exactly 2 arguments")
			}
			out := args[0]
			m := args[1]
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:632:17
				var if_result_160 flagrt.Value
				if flagrt.IsNil(m) {
					if_result_160 = out
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:634:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:636:27
					var if_result_159 flagrt.Value
					if flagrt.IsNil(out) {
						if_result_159 = flagMap
					} else {
						if_result_159 = out
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:636:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:634:15
					if_result_160 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 2 {
							panic("fn expects exactly 2 arguments")
						}
						acc := args[0]
						pair := args[1]
						for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:635:36
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:635:49
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:635:25
							return flagrt.Assoc(acc, flagrt.First(pair), Val_arity_1(pair))
						}
					}), if_result_159, m)
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:632:13
				return if_result_160
			}
		}), flagrt.NilValue, maps)
	}
}

func Merge_with_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) < 1 {
		panic("Merge_with expects at least 1 arguments")
	}
	f := args[0]
	var __rest0 = flagrt.NewArray(args[1:]...)
	for {
		_ = __rest0
		var maps = __rest0
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:642:11
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:642:3
		return flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
			if len(args) != 2 {
				panic("fn expects exactly 2 arguments")
			}
			out := args[0]
			m := args[1]
			for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:643:17
				var if_result_164 flagrt.Value
				if flagrt.IsNil(m) {
					if_result_164 = out
				} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:645:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:651:27
					var if_result_163 flagrt.Value
					if flagrt.IsNil(out) {
						if_result_163 = flagMap
					} else {
						if_result_163 = out
					}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:651:23
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:645:15
					if_result_164 = flagrt.Reduce(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
						if len(args) != 2 {
							panic("fn expects exactly 2 arguments")
						}
						acc := args[0]
						pair := args[1]
						for {
							var let_result_162 flagrt.Value
							{
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:646:33
								var k = flagrt.First(pair)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:647:33
								var v = Val_arity_1(pair)
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:648:31
								var if_result_161 flagrt.Value
								if flagrt.Contains(acc, k) {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:649:45
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:649:42
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:649:29
									if_result_161 = flagrt.Assoc(acc, k, flagrt.Call(f, flagrt.Get(acc, k), v))
								} else {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:650:29
									if_result_161 = flagrt.Assoc(acc, k, v)
								}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:648:27
								let_result_162 = if_result_161
							}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:646:25
							return let_result_162
						}
					}), if_result_163, m)
				}
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:643:13
				return if_result_164
			}
		}), flagrt.NilValue, maps)
	}
}

func Sort_arity_1(coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:657:11
		return flagrt.SortBy(Identity, coll)
	}
}
func Sort_arity_2(comp flagrt.Value, coll flagrt.Value) flagrt.Value {
	for {
//line /Users/davidhanley/projects/FLAG/internal/compiler/prologue.flag:658:16
		return flagrt.SortBy(Identity, comp, coll)
	}
}
func Sort_variadic(args ...flagrt.Value) flagrt.Value {
	if len(args) == 1 {
		return Sort_arity_1(args[0])
	}
	if len(args) == 2 {
		return Sort_arity_2(args[0], args[1])
	}
	panic("sort expects 1 or 2 arguments")
}

var Inc = flagrt.NewFunction(Inc_variadic)
var Dec = flagrt.NewFunction(Dec_variadic)
var Close = flagrt.NewFunction(Close_variadic)
var Identity = flagrt.NewFunction(Identity_variadic)
var Constantly = flagrt.NewFunction(Constantly_variadic)
var Second = flagrt.NewFunction(Second_variadic)
var Third = flagrt.NewFunction(Third_variadic)
var Fourth = flagrt.NewFunction(Fourth_variadic)
var Fifth = flagrt.NewFunction(Fifth_variadic)
var Sixth = flagrt.NewFunction(Sixth_variadic)
var Seventh = flagrt.NewFunction(Seventh_variadic)
var Eighth = flagrt.NewFunction(Eighth_variadic)
var Ninth = flagrt.NewFunction(Ninth_variadic)
var Tenth = flagrt.NewFunction(Tenth_variadic)
var Ffirst = flagrt.NewFunction(Ffirst_variadic)
var Nfirst = flagrt.NewFunction(Nfirst_variadic)
var Nnext = flagrt.NewFunction(Nnext_variadic)
var Fnnext = flagrt.NewFunction(Fnnext_variadic)
var Val = flagrt.NewFunction(Val_variadic)
var Some_q = flagrt.NewFunction(Some_q_variadic)
var True_q = flagrt.NewFunction(True_q_variadic)
var False_q = flagrt.NewFunction(False_q_variadic)
var Boolean = flagrt.NewFunction(Boolean_variadic)
var Number_q = flagrt.NewFunction(Number_q_variadic)
var Int_q = flagrt.NewFunction(Int_q_variadic)
var Float_q = flagrt.NewFunction(Float_q_variadic)
var String_q = flagrt.NewFunction(String_q_variadic)
var Symbol_q = flagrt.NewFunction(Symbol_q_variadic)
var Keyword_q = flagrt.NewFunction(Keyword_q_variadic)
var Map_q = flagrt.NewFunction(Map_q_variadic)
var Vector_q = flagrt.NewFunction(Vector_q_variadic)
var Set_q = flagrt.NewFunction(Set_q_variadic)
var Sequential_q = flagrt.NewFunction(Sequential_q_variadic)
var Coll_q = flagrt.NewFunction(Coll_q_variadic)
var Empty = flagrt.NewFunction(Empty_variadic)
var Zero_q = flagrt.NewFunction(Zero_q_variadic)
var Pos_q = flagrt.NewFunction(Pos_q_variadic)
var Neg_q = flagrt.NewFunction(Neg_q_variadic)
var Even_q = flagrt.NewFunction(Even_q_variadic)
var Odd_q = flagrt.NewFunction(Odd_q_variadic)
var Not_empty_q = flagrt.NewFunction(Not_empty_q_variadic)
var Not_any_q = flagrt.NewFunction(Not_any_q_variadic)
var Update = flagrt.NewFunction(Update_variadic)
var Get_in = flagrt.NewFunction(Get_in_variadic)
var Update_in = flagrt.NewFunction(Update_in_variadic)
var Assoc_in = flagrt.NewFunction(Assoc_in_variadic)
var Dissoc_in = flagrt.NewFunction(Dissoc_in_variadic)
var Partial = flagrt.NewFunction(Partial_variadic)
var Complement = flagrt.NewFunction(Complement_variadic)
var Fnil = flagrt.NewFunction(Fnil_variadic)
var Comp = flagrt.NewFunction(Comp_variadic)
var Iterate = flagrt.NewFunction(Iterate_variadic)
var Repeatedly = flagrt.NewFunction(Repeatedly_variadic)
var Drop_while = flagrt.NewFunction(Drop_while_variadic)
var Take_last = flagrt.NewFunction(Take_last_variadic)
var Drop_last = flagrt.NewFunction(Drop_last_variadic)
var Take_nth = flagrt.NewFunction(Take_nth_variadic)
var Split_at = flagrt.NewFunction(Split_at_variadic)
var Split_with = flagrt.NewFunction(Split_with_variadic)
var Cycle = flagrt.NewFunction(Cycle_variadic)
var Reductions = flagrt.NewFunction(Reductions_variadic)
var Frequencies = flagrt.NewFunction(Frequencies_variadic)
var Butlast = flagrt.NewFunction(Butlast_variadic)
var Reduce_kv = flagrt.NewFunction(Reduce_kv_variadic)
var Every_q = flagrt.NewFunction(Every_q_variadic)
var Every_pred = flagrt.NewFunction(Every_pred_variadic)
var Some_fn = flagrt.NewFunction(Some_fn_variadic)
var Max_key = flagrt.NewFunction(Max_key_variadic)
var Zipmap = flagrt.NewFunction(Zipmap_variadic)
var Select_keys = flagrt.NewFunction(Select_keys_variadic)
var Merge = flagrt.NewFunction(Merge_variadic)
var Merge_with = flagrt.NewFunction(Merge_with_variadic)
var Sort = flagrt.NewFunction(Sort_variadic)
var flagLong_1 = flagrt.NewLong(1)
var flagKw_file = flagrt.NewKeyword("file")
var flagKw_channel = flagrt.NewKeyword("channel")
var flagLong_2 = flagrt.NewLong(2)
var flagLong_3 = flagrt.NewLong(3)
var flagLong_4 = flagrt.NewLong(4)
var flagLong_5 = flagrt.NewLong(5)
var flagLong_6 = flagrt.NewLong(6)
var flagLong_7 = flagrt.NewLong(7)
var flagLong_8 = flagrt.NewLong(8)
var flagLong_9 = flagrt.NewLong(9)
var flagKw_int = flagrt.NewKeyword("int")
var flagKw_float = flagrt.NewKeyword("float")
var flagKw_bigint = flagrt.NewKeyword("bigint")
var flagKw_ratio = flagrt.NewKeyword("ratio")
var flagKw_string = flagrt.NewKeyword("string")
var flagKw_symbol = flagrt.NewKeyword("symbol")
var flagKw_keyword = flagrt.NewKeyword("keyword")
var flagKw_map = flagrt.NewKeyword("map")
var flagKw_record = flagrt.NewKeyword("record")
var flagKw_vector = flagrt.NewKeyword("vector")
var flagKw_set = flagrt.NewKeyword("set")
var flagKw_list = flagrt.NewKeyword("list")
var flagKw_array = flagrt.NewKeyword("array")
var flagKw_lazy_list = flagrt.NewKeyword("lazy-list")
var flagKw_range = flagrt.NewKeyword("range")
var flagVec = flagrt.NewArray()
var flagPipeVec = flagrt.NewVector()
var flagMap = flagrt.NewMap()
var flagSet = flagrt.NewSet()
var flagLong_0 = flagrt.NewLong(0)
