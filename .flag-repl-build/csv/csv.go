package csv

import (
	flagbind "flagbuild/flagbind"
	flagrt "flag-lang/runtime"
)

var _ = flagrt.NilValue
// Source namespace: csv
var Read_csv = flagbind.GoBind_csv_ReadCSV
var Read_csv_lines = flagbind.GoBind_csv_ReadCSVLines
var Read_csv_path = flagbind.GoBind_csv_ReadCSVPath
var Read_csv_reader = flagbind.GoBind_csv_ReadCSVReader
