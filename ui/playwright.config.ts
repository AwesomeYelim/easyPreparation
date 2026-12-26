import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  timeout: 30_000,
  retries: 0,
  reporter: 'list',
  /* 화면 검사(layout.spec.ts)의 고치기 전 그림. 같은 PC 에서만 비교가 맞으므로 저장소에 올리지 않는다 */
  snapshotPathTemplate: '{testDir}/.before/{arg}{ext}',
  use: {
    baseURL: process.env.UI_URL || 'http://localhost:3000', // 운영 빌드를 볼 때는 UI_URL 로 바꾼다
    headless: true,
    screenshot: 'only-on-failure',
    launchOptions: { executablePath: process.env.PW_CHROMIUM }, // 이 버전의 브라우저가 없으면 이미 있는 것을 쓴다
  },
  projects: [
    {
      name: 'chromium',
      use: { browserName: 'chromium' },
    },
  ],
  /* make dev 가 실행 중인 상태에서 테스트를 전제하므로 webServer 설정 없음 */
  webServer: undefined,
});
