import type { Metadata } from "next";
import { BUSINESS } from "../lib/business";
import { Clause, ContactText, Items, LegalPage } from "../components/legal";

export const metadata: Metadata = {
  title: "개인정보처리방침 — 이지프렙 (easyPreparation)",
};

export default function PrivacyPage() {
  return (
    <LegalPage title="개인정보처리방침">
      <p>
        판매자는 easyPreparation 을 운영하면서 꼭 필요한 정보만 처리합니다. 예배
        자료, 교회 정보, YouTube 연동 정보 같은 앱 데이터는 이용자의 PC 에만
        저장되며 판매자에게 전송되지 않습니다.
      </p>

      <Clause title="1. 처리하는 정보와 목적">
        <Items
          items={[
            "Pro 결제·라이선스: 기기 식별값(PC 네트워크 장치 정보로 만든 해시값), 라이선스 키, 주문번호, 결제 키, 결제 금액, 결제·만료 일시 — 라이선스 발급·확인, 환불 처리",
            "카드 번호 등 결제 수단 정보는 토스페이먼츠가 직접 처리하며 판매자는 받지 않습니다.",
            "문제 신고(앱의 \"문제 신고\" 버튼을 누른 경우만): 이용자가 적은 내용과 첨부한 그림, 앱 버전·운영체제, 기기 식별값, 앱 상태(순서 개수·방송 상태 등), 최근 앱 로그 200줄(개인 정보로 보이는 값은 지우고 보냄) — 오류 확인과 수정",
            "웹사이트 방문: 호스팅 업체가 남기는 접속 기록(IP 주소, 접속 시각, 브라우저 정보). 이 사이트는 광고·분석용 쿠키를 쓰지 않습니다.",
          ]}
        />
      </Clause>

      <Clause title="2. 보유 기간">
        <Items
          items={[
            "계약·결제·환불 기록: 5년 (전자상거래 등에서의 소비자보호에 관한 법률)",
            "소비자 불만·분쟁 처리 기록: 3년 (같은 법)",
            "라이선스 정보: 이용 기간이 끝난 뒤 위 결제 기록 보관 기간까지",
            "문제 신고: 처리가 끝난 뒤 1년 안에 삭제",
          ]}
        />
      </Clause>

      <Clause title="3. 처리 위탁과 국외 이전">
        <p>서비스 운영을 위해 아래 업체에 처리를 맡깁니다.</p>
        <Items
          items={[
            "토스페이먼츠(주) — 결제 처리 (국내)",
            "Cloudflare, Inc. — 라이선스 서버 운영·라이선스 정보 저장 (미국 등, 결제·라이선스 확인 때 네트워크로 전송)",
            "GitHub, Inc. — 문제 신고 내용 보관 (미국, 신고할 때 네트워크로 전송)",
            "Vercel Inc. — 이 웹사이트 호스팅 (미국)",
          ]}
        />
        <p>
          국외 이전을 원하지 않으면 문제 신고 기능을 쓰지 않거나 Free 플랜으로
          쓰면 됩니다. 이 경우 해당 기능만 쓸 수 없습니다.
        </p>
      </Clause>

      <Clause title="4. 제3자 제공">
        <p>법령에 따른 요청이 있는 경우를 빼고는 개인정보를 제3자에게 제공하지 않습니다.</p>
      </Clause>

      <Clause title="5. 이용자의 권리">
        <p>
          이용자는 자기 정보의 열람·정정·삭제·처리 정지를 요청할 수 있습니다.{" "}
          <ContactText /> 로 요청하면 10일 안에 처리합니다. 단, 법령이 보관을 정한
          결제 기록은 그 기간 동안 삭제할 수 없습니다.
        </p>
      </Clause>

      <Clause title="6. 파기">
        <p>
          보유 기간이 끝난 정보는 복구할 수 없는 방법으로 지체 없이 삭제합니다.
        </p>
      </Clause>

      <Clause title="7. 개인정보 보호책임자">
        <Items
          items={[
            `책임자: ${BUSINESS.owner || "대표자 (사이트 하단 참고)"}`,
            <>
              연락처: <ContactText />
            </>,
          ]}
        />
        <p>
          개인정보 침해 신고·상담은 개인정보침해신고센터(국번 없이 118,
          privacy.kisa.or.kr)에도 할 수 있습니다.
        </p>
      </Clause>
    </LegalPage>
  );
}
