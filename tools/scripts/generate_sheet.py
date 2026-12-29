"""
스프레드시트(xlsx) 생성 스크립트 템플릿
usage: python generate_sheet.py <출력경로> [--data <json_file>]

생성된 .xlsx 파일은 drive_uploadFile MCP tool로 업로드하거나
upload_sheet.py 로 Google Sheets 변환 업로드 가능.
"""

import sys
import os
import argparse
import json
import tempfile

import openpyxl
from openpyxl.styles import Font, PatternFill, Alignment


# ── 스타일 헬퍼 ────────────────────────────────────────────

def fill(hex_color: str) -> PatternFill:
    return PatternFill("solid", fgColor=hex_color.lstrip("#"))


def header_cell(ws, row: int, col: int, value,
                bg="1A237E", fg="FFFFFF", size=10, bold=True, center=False):
    """헤더 스타일 셀 작성"""
    cell = ws.cell(row=row, column=col, value=value)
    cell.fill = fill(bg)
    cell.font = Font(bold=bold, size=size, color=fg)
    cell.alignment = Alignment(
        horizontal="center" if center else "left",
        vertical="center",
        wrap_text=True,
    )
    return cell


def data_cell(ws, row: int, col: int, value, bg=None, bold=False):
    """데이터 셀 작성"""
    cell = ws.cell(row=row, column=col, value=value)
    if bg:
        cell.fill = fill(bg)
    cell.font = Font(bold=bold, size=10)
    cell.alignment = Alignment(horizontal="left", vertical="center", wrap_text=True)
    return cell


def title_row(ws, row: int, col_span: int, value,
              bg="1A237E", fg="FFFFFF", size=14):
    """병합 타이틀 행 작성"""
    ws.merge_cells(
        start_row=row, start_column=1,
        end_row=row, end_column=col_span,
    )
    cell = ws.cell(row=row, column=1, value=value)
    cell.fill = fill(bg)
    cell.font = Font(bold=True, size=size, color=fg)
    cell.alignment = Alignment(horizontal="center", vertical="center")
    ws.row_dimensions[row].height = 28
    return cell


def section_header(ws, row: int, value, bg="3949AB", fg="FFFFFF"):
    """섹션 구분 헤더"""
    cell = ws.cell(row=row, column=1, value=value)
    cell.fill = fill(bg)
    cell.font = Font(bold=True, size=11, color=fg)
    return cell


# ── 시트 빌더 ─────────────────────────────────────────────

def _build_overview(wb, data: dict):
    ws = wb.create_sheet("개요")
    title_row(ws, 1, 3, data.get("title", "분석 보고서"), bg="1A237E", size=16)
    title_row(ws, 2, 3, data.get("subtitle", ""), bg="E8EAF6", fg="000000", size=10)

    section_header(ws, 4, "■ 모듈 기본 정보", bg="3949AB")
    for i, h in enumerate(["항목", "값", "비고"], 1):
        header_cell(ws, 5, i, h, bg="5C6BC0")
    for r, row in enumerate(data.get("info_rows", []), 6):
        for c, val in enumerate(row, 1):
            data_cell(ws, r, c, val)

    base_row = 6 + len(data.get("info_rows", [])) + 2
    section_header(ws, base_row, "■ 패키지 구조", bg="3949AB")
    for i, h in enumerate(["패키지", "주요 파일", "역할"], 1):
        header_cell(ws, base_row + 1, i, h, bg="5C6BC0")
    for r, row in enumerate(data.get("package_rows", []), base_row + 2):
        for c, val in enumerate(row, 1):
            data_cell(ws, r, c, val)

    ws.column_dimensions["A"].width = 22
    ws.column_dimensions["B"].width = 45
    ws.column_dimensions["C"].width = 45


def _build_startup(wb, data: dict):
    ws = wb.create_sheet("기동 흐름")
    title_row(ws, 1, 4, data.get("title", "기동 흐름"), bg="1B5E20", size=14)

    for i, h in enumerate(["순서", "함수", "패키지", "설명"], 1):
        header_cell(ws, 3, i, h, bg="2E7D32")
    for r, row in enumerate(data.get("steps", []), 4):
        for c, val in enumerate(row, 1):
            data_cell(ws, r, c, val)

    base = 4 + len(data.get("steps", [])) + 2
    section_header(ws, base, "■ 생성되는 고루틴", bg="1B5E20")
    for i, h in enumerate(["고루틴", "기동 위치", "역할"], 1):
        header_cell(ws, base + 1, i, h, bg="388E3C")
    for r, row in enumerate(data.get("routines", []), base + 2):
        for c, val in enumerate(row, 1):
            data_cell(ws, r, c, val)

    ws.column_dimensions["A"].width = 15
    ws.column_dimensions["B"].width = 40
    ws.column_dimensions["C"].width = 28
    ws.column_dimensions["D"].width = 55


def _build_functions(wb, data: dict):
    pkg_colors = data.get("pkg_colors", {})
    funcs = data.get("functions", [])

    ws = wb.create_sheet("함수 목록")
    title_row(ws, 1, 4, f"전체 함수 목록 ({len(funcs)}개)", bg="4A148C", size=14)

    for i, h in enumerate(["패키지", "함수명", "분류", "설명"], 1):
        header_cell(ws, 3, i, h, bg="6A1B9A")
    for r, (pkg, fn, cat, desc) in enumerate(funcs, 4):
        bg = pkg_colors.get(pkg, "FFFFFF")
        data_cell(ws, r, 1, pkg, bg=bg)
        data_cell(ws, r, 2, fn,  bg=bg, bold=True)
        data_cell(ws, r, 3, cat, bg=bg)
        data_cell(ws, r, 4, desc, bg=bg)

    ws.column_dimensions["A"].width = 22
    ws.column_dimensions["B"].width = 32
    ws.column_dimensions["C"].width = 14
    ws.column_dimensions["D"].width = 50


def _build_flow(wb, data: dict):
    ws = wb.create_sheet("처리 흐름")
    title_row(ws, 1, 4, data.get("title", "처리 흐름"), bg="BF360C", size=14)

    row = 3
    for section in data.get("sections", []):
        section_header(ws, row, section["name"], bg="BF360C")
        row += 1
        for i, h in enumerate(section["headers"], 1):
            header_cell(ws, row, i, h, bg="D84315")
        row += 1
        for r_data in section["rows"]:
            for c, val in enumerate(r_data, 1):
                data_cell(ws, row, c, val)
            row += 1
        row += 1

    ws.column_dimensions["A"].width = 20
    ws.column_dimensions["B"].width = 35
    ws.column_dimensions["C"].width = 42
    ws.column_dimensions["D"].width = 45


def _build_deps(wb, data: dict):
    ws = wb.create_sheet("의존성")
    title_row(ws, 1, 5, data.get("title", "의존성"), bg="006064", size=14)

    row = 3
    for section in data.get("sections", []):
        section_header(ws, row, section["name"], bg="006064")
        row += 1
        for i, h in enumerate(section["headers"], 1):
            header_cell(ws, row, i, h, bg="00838F")
        row += 1
        for r_data in section["rows"]:
            for c, val in enumerate(r_data, 1):
                data_cell(ws, row, c, val)
            row += 1
        row += 1

    ws.column_dimensions["A"].width = 22
    ws.column_dimensions["B"].width = 25
    ws.column_dimensions["C"].width = 15
    ws.column_dimensions["D"].width = 28
    ws.column_dimensions["E"].width = 40


# ── build() ───────────────────────────────────────────────

def build(output_path: str, data: dict) -> str:
    wb = openpyxl.Workbook()
    del wb["Sheet"]  # 기본 시트 제거

    # ── 여기서부터 시트 내용 추가 ──────────────────────────────
    _build_overview(wb, data.get("overview", {}))
    _build_startup(wb, data.get("startup", {}))
    _build_functions(wb, data.get("functions", {}))
    _build_flow(wb, data.get("flow", {}))
    _build_deps(wb, data.get("deps", {}))
    # ── 시트 내용 끝 ──────────────────────────────────────────

    wb.save(output_path)
    return output_path


# ── 기본 데이터 (예시) ─────────────────────────────────────

def _default_data() -> dict:
    return {
        "overview": {
            "title": "모듈 분석 보고서",
            "subtitle": "예시",
            "info_rows": [
                ("모듈명", "example", "예시 1"),
                ("엔트리 포인트", "main.go", "예시 2"),
            ],
            "package_rows": [
                ("example/", "main.go", "예시 1"),
                ("store/", "store.go", "예시 2"),
            ],
        },
        "startup": {
            "title": "기동 흐름",
            "steps": [
                ("1", "LoadConfig", "example", "예시 1"),
                ("2", "Run", "example", "예시 2"),
            ],
            "routines": [
                ("worker", "Run", "예시 1"),
            ],
        },
        "functions": {
            "pkg_colors": {
                "example": "E3F2FD", "store": "E8F5E9",
            },
            "functions": [
                ("example", "LoadConfig", "초기화", "예시 1"),
                ("example", "Run", "실행", "예시 2"),
                ("store", "Save", "저장", "예시 3"),
            ],
        },
        "flow": {
            "title": "처리 흐름",
            "sections": [
                {
                    "name": "■ 요청 처리 흐름",
                    "headers": ["단계", "컴포넌트", "함수", "설명"],
                    "rows": [
                        ("1. 요청", "example", "Run", "예시 1"),
                        ("2. 저장", "store", "Save", "예시 2"),
                    ],
                },
            ],
        },
        "deps": {
            "title": "의존성",
            "sections": [
                {
                    "name": "■ 외부 서비스 연동",
                    "headers": ["서비스", "프로토콜", "방향", "주요 함수", "설명"],
                    "rows": [
                        ("예시 서비스", "HTTP", "요청", "Run", "예시 1"),
                    ],
                },
            ],
        },
    }


# ── main ──────────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(description="xlsx 생성")
    parser.add_argument("output", nargs="?", default=None,
                        help="출력 파일 경로 (기본: /tmp/output.xlsx)")
    parser.add_argument("--data", default=None,
                        help="JSON 데이터 파일 경로")
    args = parser.parse_args()

    data = _default_data()
    if args.data and os.path.exists(args.data):
        with open(args.data, encoding="utf-8") as f:
            data = json.load(f)

    output_path = args.output or os.path.join(tempfile.gettempdir(), "output.xlsx")
    result = build(output_path, data)
    print(result)


if __name__ == "__main__":
    main()
