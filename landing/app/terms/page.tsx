import type { Metadata } from "next";
import { Clause, ContactText, Items, LegalPage } from "../components/legal";

export const metadata: Metadata = {
  title: "이용약관 — 이지프렙 (easyPreparation)",
};

export default function TermsPage() {
  return (
    <LegalPage title="이용약관">
      <Clause title="제1조 (목적)">
        <p>
          이 약관은 판매자(사이트 하단에 표시된 사업자, 이하 &ldquo;판매자&rdquo;)가
          제공하는 easyPreparation 소프트웨어와 관련 서비스(이하 &ldquo;서비스&rdquo;)의
          이용 조건과 절차, 판매자와 이용자의 권리·의무를 정합니다.
        </p>
      </Clause>

      <Clause title="제2조 (용어)">
        <Items
          items={[
            "앱: 이용자의 PC 에 설치해 쓰는 easyPreparation 데스크톱·서버 프로그램",
            "Free 플랜: 결제 없이 쓰는 기본 기능",
            "Pro 이용권: 결제하고 정해진 기간 동안 방송 자동화 기능을 쓰는 권리",
            "라이선스 키: Pro 이용권을 앱에 등록하는 데 쓰는 키",
          ]}
        />
      </Clause>

      <Clause title="제3조 (약관의 효력과 변경)">
        <p>
          이 약관은 이 사이트에 게시해 효력이 생깁니다. 판매자는 관련 법령을 어기지
          않는 범위에서 약관을 바꿀 수 있으며, 바꿀 때는 시행 7일 전(이용자에게
          불리한 변경은 30일 전)부터 이 사이트에 알립니다.
        </p>
      </Clause>

      <Clause title="제4조 (서비스 내용)">
        <Items
          items={[
            "Free 플랜: 주보 PDF, 찬송 악보, 성경, 예배 화면, 폰 리모컨 등 요금제 페이지에 적힌 기본 기능",
            "Pro 이용권: OBS 자동 전환, 자동 스케줄러, YouTube 라이브 연동, 썸네일 자동 생성 등 요금제 페이지에 적힌 기능",
            "기능의 구체적인 범위는 요금제 페이지와 앱의 안내를 따릅니다.",
          ]}
        />
      </Clause>

      <Clause title="제5조 (결제와 이용 기간)">
        <Items
          items={[
            "Pro 이용권은 앱 안의 라이선스 화면에서 결제하며, 결제는 토스페이먼츠를 통해 처리됩니다.",
            "12개월 이용권은 결제한 날부터 12개월 동안 쓸 수 있고, 만료 30일 전부터 연장할 수 있습니다. 연장하면 기존 만료일 뒤로 기간이 붙습니다.",
            "월 이용권은 매달 같은 날 자동으로 결제되며, 해지하면 다음 결제부터 청구되지 않습니다.",
            "표시된 가격은 부가가치세를 포함한 금액입니다.",
          ]}
        />
      </Clause>

      <Clause title="제6조 (라이선스 사용 범위)">
        <Items
          items={[
            "라이선스 키 하나는 PC 한 대에 등록해 씁니다.",
            "라이선스 키를 다른 사람에게 팔거나 빌려주거나 공개할 수 없습니다.",
            "앱의 라이선스 확인 기능을 우회하거나 고쳐서 쓰면 이용권을 해지할 수 있습니다.",
          ]}
        />
      </Clause>

      <Clause title="제7조 (청약철회와 환불)">
        <p>
          청약철회와 환불은{" "}
          <a href="/refund" className="text-accent-light hover:text-white">
            환불 규정
          </a>
          을 따릅니다.
        </p>
      </Clause>

      <Clause title="제8조 (이용자의 의무)">
        <Items
          items={[
            "찬양 가사·영상·이미지 등 앱으로 송출하는 자료의 저작권(예배 송출 라이선스 등)은 이용자가 확인하고 책임집니다.",
            "예배 자료와 설정은 이용자의 PC 에 저장되므로, 필요한 백업은 이용자가 합니다.",
          ]}
        />
      </Clause>

      <Clause title="제9조 (서비스의 변경과 중단)">
        <p>
          판매자는 기능 개선을 위해 앱을 업데이트할 수 있습니다. 판매를 중단하는
          경우 30일 전에 알리고, 남은 이용 기간에 대해서는 날짜 비율로 환불합니다.
        </p>
      </Clause>

      <Clause title="제10조 (책임의 제한)">
        <Items
          items={[
            "OBS, YouTube 등 외부 프로그램·서비스의 장애나 정책 변경으로 생긴 문제는 판매자의 고의나 중대한 과실이 없으면 책임지지 않습니다.",
            "방송 송출은 이용자의 PC·네트워크 환경에 영향을 받으므로, 중요한 예배 전에는 미리 리허설하기를 권합니다.",
            "판매자의 책임은 관련 법령이 허용하는 범위에서 이용자가 최근 12개월 동안 낸 이용 요금을 넘지 않습니다.",
          ]}
        />
      </Clause>

      <Clause title="제11조 (분쟁 해결)">
        <p>
          서비스 이용과 관련한 문의와 불만은 <ContactText /> 로 받습니다. 분쟁이
          생기면 대한민국 법을 따르며, 관할 법원은 민사소송법에 따릅니다.
        </p>
      </Clause>
    </LegalPage>
  );
}
