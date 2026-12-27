---
name: layout-check
description: 화면(ui/)을 고치는 순서. 고치기 전 그림을 남기고, 고친 뒤 같은 화면을 다시 띄워 잘림·겹침과 의도하지 않은 변화를 찾고, 전후 그림을 보여 준다. ui/ 의 화면 파일을 고치기 전에, "버튼이 잘려", "화면이 깨져", "레이아웃 봐줘", "전후로 보여줘" 같은 요청에 사용.
---

## 지금 상태
- 개발 서버(:3000): !`curl -s -o /dev/null -m 5 -w '%{http_code}' http://localhost:3000/bulletin/ || echo "꺼짐"`
- 받아 둔 브라우저: !`find "$HOME/AppData/Local/ms-playwright" "$HOME/.cache/ms-playwright" "${PLAYWRIGHT_BROWSERS_PATH:-/none}" -maxdepth 3 -type f -name '*headless*shell*' ! -name 'LICENSE*' 2>/dev/null | grep . || echo "없음"`
- 남아 있는 고치기 전 그림: !`ls ui/e2e/.before 2>/dev/null | wc -l`장

---

사용자가 정한 순서다(2026-12-25). 화면을 고칠 때마다 끝까지 따른다. 목적은 "고친 곳만 바뀌었다"를 그림으로 증명하는 것이다.

1. **고치기 전 그림을 남긴다** — 파일을 고치기 전에 한다.
   ```bash
   cd ui && npm run test:layout:before
   ```
   - 고칠 화면이 `ui/e2e/layout.spec.ts` 의 `SCREENS` 에 없으면 먼저 한 줄 넣는다.
   - 이미 깨진 곳이 있으면 실패로 끝난다. 정상이다. `ui/e2e/.before/깨진-*.png` 에 빨간 칸으로 표시된다.
   - 고칠 고장이 여기서 안 잡히면 검사 규칙(`layoutChecker.ts`)과 일부러 깨뜨린 화면(`layoutChecker.spec.ts`)에 먼저 더한다.
2. **고친다** — 필요한 클래스만 바꾼다. 좁은 창 배치 규칙은 `ui/CLAUDE.md` 에 있다.
3. **같은 검사를 다시 돌린다**
   ```bash
   cd ui && npm run test:layout 2>&1 | sed 's/\x1b\[[0-9;]*m//g' | grep -E '^ +[0-9]+ (passed|failed)|Error: |^ +\+ +"'
   ```
   - `+ "버튼이 잘림: …"` 같은 줄은 깨진 곳이다. 하나도 없어야 한다.
   - "그림이 고치기 전과 같은가" 줄은 달라진 화면이다. 고치려던 화면·폭만 있어야 한다. 다른 것이 하나라도 있으면 회귀이니 되돌아가 고친다.
   - 달라진 화면은 `ui/test-results/` 의 `*-actual.png` 를 직접 열어 본다. 검사는 색·간격·정렬과 짧은 버튼 글자가 두 줄로 꺾이는 것을 못 잡는다.
4. **검사 밖을 본다** — `SCREENS` 에 없는 것 중 이번 수정이 닿는 곳: Studio 의 다른 탭, 설정·확인 창, 폰 리모컨(`/mobile`), 같은 컴포넌트를 쓰는 다른 화면.
5. **운영 빌드** — 새 CSS 문법을 처음 썼거나 릴리스 전일 때만.
   - `ui/` 안에서 `next build` 를 돌리지 않는다. 켜 둔 개발 서버와 `.next` 를 같이 써서 개발 화면이 깨진다.
   - 임시 폴더에 `ui` 를 복사하고 `node_modules` 는 연결(Windows `mklink /J`, 그 밖은 `ln -s`)로 붙인다. 거기서 `NEXT_PUBLIC_API_BASE_URL= NEXT_PUBLIC_WS_URL= npx next build` 뒤 `python3 -m http.server 4173 -d out`.
   - 1번을 지금 개발 화면으로 다시 뜨고 `UI_URL=http://localhost:4173 npm run test:layout`. 달라진 화면이 없어야 한다.
   - 지울 때는 연결부터 끊는다(Windows `cmd /c rmdir <연결>`). 연결된 채로 지우면 진짜 `node_modules` 가 지워질 수 있다.
6. **전후 그림을 보낸다** — 사용자는 긴 보고서 대신 그림으로 보기를 원한다.
   ```bash
   python3 tools/ui-tests/ui-before-after.py <Downloads 폴더>/layout-<날짜>.gif
   ```
   글은 짧게: 무엇이 깨져 있었는지, 지금 어떻게 보이는지, 확인하지 못한 것. "회귀 없음"은 무엇과 비교했는지(화면 수, 창 폭)와 같이 쓴다.
7. **커밋·push 는 승인받고** 한다. 그 뒤 CI 를 보고 `docs/context.md` 를 고친다. 끝나면 `ui/e2e/.before` 를 지운다.

## 막힐 때
- `Executable doesn't exist`: 위 "받아 둔 브라우저" 경로를 `PW_CHROMIUM=<경로>` 로 앞에 붙인다. 받아 둔 것이 있으면 새로 받지 않는다. 받으면 편집할 때마다 도는 옛 화면 비교 훅(`tools/hooks/visual-regression.sh`)이 깨어나 켜져 있는 앱의 `/display` 를 연다. "없음"일 때만 `npx playwright install chromium-headless-shell`.
- 개발 서버가 꺼져 있으면 `cd ui && npx next dev -p 3000` 만 띄운다. Go 서버는 필요 없다. 요청은 시험용 자료(`layoutData.ts`)가 대신 답해서 켜져 있는 앱의 자료를 읽거나 고치지 않는다.
- 전후 비교는 같은 PC 에서만 한다. 글꼴이 다르면 전부 달라진 것으로 나온다.

추가 요청: $ARGUMENTS
