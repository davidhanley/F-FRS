package main

import (
	flagrepl "flag-lang/repl"
	flagpkg1 "flagbuild/burp"
	flagpkg0 "flagbuild/csv"
	"fmt"
	"os"
)

func main() {
	if err := flagrepl.RunProject(os.Stdin, os.Stdout, flagrepl.RunOptions{Bindings: []flagrepl.Binding{
		{FlagName: "read-csv", QualName: "csv/read-csv", GoIdent: "Read_csv", Value: flagpkg0.Read_csv},
		{FlagName: "read-csv-path", QualName: "csv/read-csv-path", GoIdent: "Read_csv_path", Value: flagpkg0.Read_csv_path},
		{FlagName: "read-csv-reader", QualName: "csv/read-csv-reader", GoIdent: "Read_csv_reader", Value: flagpkg0.Read_csv_reader},
		{FlagName: "read-csv-lines", QualName: "csv/read-csv-lines", GoIdent: "Read_csv_lines", Value: flagpkg0.Read_csv_lines},
		{FlagName: "html", QualName: "burp/html", GoIdent: "Html", Value: flagpkg1.Html},
		{FlagName: "html5", QualName: "burp/html5", GoIdent: "Html5", Value: flagpkg1.Html5},
		{FlagName: "escape", QualName: "burp/escape", GoIdent: "Escape", Value: flagpkg1.Escape},
		{FlagName: "raw", QualName: "burp/raw", GoIdent: "Raw", Value: flagpkg1.Raw},
		{FlagName: "fractions", QualName: "frs/fractions", GoIdent: "fractions", Value: fractions},
		{FlagName: "get-scores-list", QualName: "frs/get-scores-list", GoIdent: "get_scores_list", Value: get_scores_list},
		{FlagName: "gender-from-string", QualName: "frs/gender-from-string", GoIdent: "gender_from_string", Value: gender_from_string},
		{FlagName: "get-sex-from-string", QualName: "frs/get-sex-from-string", GoIdent: "get_sex_from_string", Value: get_sex_from_string},
		{FlagName: "safe-parse-int", QualName: "frs/safe-parse-int", GoIdent: "safe_parse_int", Value: safe_parse_int},
		{FlagName: "process-lines", QualName: "frs/process-lines", GoIdent: "process_lines", Value: process_lines},
		{FlagName: "name-translator-factory", QualName: "frs/name-translator-factory", GoIdent: "name_translator_factory", Value: name_translator_factory},
		{FlagName: "foreign-marker-factory", QualName: "frs/foreign-marker-factory", GoIdent: "foreign_marker_factory", Value: foreign_marker_factory},
		{FlagName: "translate-name", QualName: "frs/translate-name", GoIdent: "translate_name", Value: translate_name},
		{FlagName: "foreign-name?", QualName: "frs/foreign-name?", GoIdent: "foreign_name_q", Value: foreign_name_q},
		{FlagName: "normalize-athlete", QualName: "frs/normalize-athlete", GoIdent: "normalize_athlete", Value: normalize_athlete},
		{FlagName: "athlete-from-row", QualName: "frs/athlete-from-row", GoIdent: "athlete_from_row", Value: athlete_from_row},
		{FlagName: "parse-date", QualName: "frs/parse-date", GoIdent: "parse_date", Value: parse_date},
		{FlagName: "parse-name-and-category", QualName: "frs/parse-name-and-category", GoIdent: "parse_name_and_category", Value: parse_name_and_category},
		{FlagName: "to-url", QualName: "frs/to-url", GoIdent: "to_url", Value: to_url},
		{FlagName: "distinct-by-key", QualName: "frs/distinct-by-key", GoIdent: "distinct_by_key", Value: distinct_by_key},
		{FlagName: "distinct-athletes", QualName: "frs/distinct-athletes", GoIdent: "distinct_athletes", Value: distinct_athletes},
		{FlagName: "add-scores-and-rank", QualName: "frs/add-scores-and-rank", GoIdent: "add_scores_and_rank", Value: add_scores_and_rank},
		{FlagName: "gender-fields", QualName: "frs/gender-fields", GoIdent: "gender_fields", Value: gender_fields},
		{FlagName: "athletes-for-gender", QualName: "frs/athletes-for-gender", GoIdent: "athletes_for_gender", Value: athletes_for_gender},
		{FlagName: "distinct-separate", QualName: "frs/distinct-separate", GoIdent: "distinct_separate", Value: distinct_separate},
		{FlagName: "get-race-from-csv-strings", QualName: "frs/get-race-from-csv-strings", GoIdent: "get_race_from_csv_strings", Value: get_race_from_csv_strings},
		{FlagName: "trim-and-upper", QualName: "frs/trim-and-upper", GoIdent: "trim_and_upper", Value: trim_and_upper},
		{FlagName: "clean-line", QualName: "frs/clean-line", GoIdent: "clean_line", Value: clean_line},
		{FlagName: "read-csv-file-into", QualName: "frs/read-csv-file-into", GoIdent: "read_csv_file_into", Value: read_csv_file_into},
		{FlagName: "scan-directories", QualName: "frs/scan-directories", GoIdent: "scan_directories", Value: scan_directories},
		{FlagName: "read-csv-race", QualName: "frs/read-csv-race", GoIdent: "read_csv_race", Value: read_csv_race},
		{FlagName: "partition-when", QualName: "frs/partition-when", GoIdent: "partition_when", Value: partition_when},
		{FlagName: "ages-compatible?", QualName: "frs/ages-compatible?", GoIdent: "ages_compatible_q", Value: ages_compatible_q},
		{FlagName: "partition-athlete", QualName: "frs/partition-athlete", GoIdent: "partition_athlete", Value: partition_athlete},
		{FlagName: "create-athlete-row", QualName: "frs/create-athlete-row", GoIdent: "create_athlete_row", Value: create_athlete_row},
		{FlagName: "distinct-by-race-max-points", QualName: "frs/distinct-by-race-max-points", GoIdent: "distinct_by_race_max_points", Value: distinct_by_race_max_points},
		{FlagName: "one-year-ago", QualName: "frs/one-year-ago", GoIdent: "one_year_ago", Value: one_year_ago},
		{FlagName: "recent-enough?", QualName: "frs/recent-enough?", GoIdent: "recent_enough_q", Value: recent_enough_q},
		{FlagName: "write-header", QualName: "frs/write-header", GoIdent: "write_header", Value: write_header},
		{FlagName: "name-and-category", QualName: "frs/name-and-category", GoIdent: "name_and_category", Value: name_and_category},
		{FlagName: "write-races-considered", QualName: "frs/write-races-considered", GoIdent: "write_races_considered", Value: write_races_considered},
		{FlagName: "transformers", QualName: "frs/transformers", GoIdent: "transformers", Value: transformers},
		{FlagName: "value-fn", QualName: "frs/value-fn", GoIdent: "value_fn", Value: value_fn},
		{FlagName: "read-json-race", QualName: "frs/read-json-race", GoIdent: "read_json_race", Value: read_json_race},
		{FlagName: "read-race", QualName: "frs/read-race", GoIdent: "read_race", Value: read_race},
		{FlagName: "categories", QualName: "frs/categories", GoIdent: "categories", Value: categories},
		{FlagName: "category-fields", QualName: "frs/category-fields", GoIdent: "category_fields", Value: category_fields},
		{FlagName: "compute-sex-results", QualName: "frs/compute-sex-results", GoIdent: "compute_sex_results", Value: compute_sex_results},
		{FlagName: "load-recent-races", QualName: "frs/load-recent-races", GoIdent: "load_recent_races", Value: load_recent_races},
		{FlagName: "compute-overall-result-sheet-from-races", QualName: "frs/compute-overall-result-sheet-from-races", GoIdent: "compute_overall_result_sheet_from_races", Value: compute_overall_result_sheet_from_races},
		{FlagName: "format-points", QualName: "frs/format-points", GoIdent: "format_points", Value: format_points},
		{FlagName: "add-row-ranks", QualName: "frs/add-row-ranks", GoIdent: "add_row_ranks", Value: add_row_ranks},
		{FlagName: "make-athlete-table-row", QualName: "frs/make-athlete-table-row", GoIdent: "make_athlete_table_row", Value: make_athlete_table_row},
		{FlagName: "age-range-str", QualName: "frs/age-range-str", GoIdent: "age_range_str", Value: age_range_str},
		{FlagName: "sheet-filename", QualName: "frs/sheet-filename", GoIdent: "sheet_filename", Value: sheet_filename},
		{FlagName: "gender-tab-label", QualName: "frs/gender-tab-label", GoIdent: "gender_tab_label", Value: gender_tab_label},
		{FlagName: "age-tab-label", QualName: "frs/age-tab-label", GoIdent: "age_tab_label", Value: age_tab_label},
		{FlagName: "html-option", QualName: "frs/html-option", GoIdent: "html_option", Value: html_option},
		{FlagName: "print-to-file", QualName: "frs/print-to-file", GoIdent: "print_to_file", Value: print_to_file},
		{FlagName: "age-ranges", QualName: "frs/age-ranges", GoIdent: "age_ranges", Value: age_ranges},
		{FlagName: "index-page-html", QualName: "frs/index-page-html", GoIdent: "index_page_html", Value: index_page_html},
		{FlagName: "write-index", QualName: "frs/write-index", GoIdent: "write_index", Value: write_index},
		{FlagName: "filter-ages", QualName: "frs/filter-ages", GoIdent: "filter_ages", Value: filter_ages},
		{FlagName: "make-sheets", QualName: "frs/make-sheets", GoIdent: "make_sheets", Value: make_sheets},
		{FlagName: "main", QualName: "frs/main", GoIdent: "flag_main", Value: flag_main},
	}}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
