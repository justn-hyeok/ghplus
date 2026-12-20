export const repo = "https://github.com/justn-hyeok/ghplus";
export const languages = ["en", "ko"] as const;
export type Language = (typeof languages)[number];
export const home = (lang: Language) => (lang === "ko" ? "/ghplus/ko/" : "/ghplus/");

export function guides(lang: Language) {
  const t = (en: string, ko: string) => (lang === "ko" ? ko : en);
  return [
    {
      slug: "github-cli-multiple-accounts",
      label: t("Multiple GitHub accounts", "GitHub 계정 여러 개 쓰기"),
      title: t(
        "How do I use multiple GitHub accounts with GitHub CLI?",
        "GitHub CLI에서 회사 계정과 개인 계정을 같이 쓰려면?",
      ),
      description: t(
        "Save both logins in GitHub CLI, then use ghp use to bind a profile to each repo or Git worktree. Your other terminals keep their active gh account.",
        "GitHub CLI에 두 계정으로 로그인한 뒤 ghp use로 저장소마다 프로필을 지정하세요. 같은 저장소의 Git 워크트리에도 서로 다른 계정을 연결할 수 있습니다.",
      ),
      steps: [
        [
          t("Check your saved logins", "로그인부터 확인하세요"),
          "gh auth status\ngh auth login --hostname github.com",
          t(
            "Run the second command for each missing account. If both are listed, skip it. gh auth switch changes the active login for other shells sharing that gh configuration.",
            "두 계정이 이미 보이면 두 번째 명령은 건너뛰세요. 빠진 계정만 로그인하면 됩니다. gh auth switch를 쓰면 같은 설정을 쓰는 다른 터미널의 기본 계정도 바뀝니다.",
          ),
        ],
        [
          t("Name the accounts once", "계정에 이름 붙이기"),
          "ghp profile add personal alice\nghp profile add work alice-work",
          t(
            "Replace alice and alice-work with your GitHub usernames. Personal and work are local profile names. GitHub CLI keeps the credentials.",
            "alice와 alice-work는 본인의 GitHub 아이디로 바꾸세요. personal과 work는 내 PC에서 쓸 이름입니다. 인증 정보는 gh가 보관합니다.",
          ),
        ],
        [
          t("Open your personal repo", "개인 저장소에서"),
          "ghp use personal\nghp whoami",
          t(
            "Expect personal → github.com/alice with the sample login. whoami reads the local binding even offline.",
            "예시 계정이라면 personal → github.com/alice가 나옵니다. whoami는 인터넷 연결 없이도 로컬 설정을 보여줍니다.",
          ),
        ],
        [
          t("Open your work repo in another terminal", "다른 터미널에서 회사 저장소를 열고"),
          "ghp use work\nghp doctor\nghp --expect-login alice-work pr list",
          t(
            "doctor verifies authentication. The last command stops if the login differs. Run ghp unbind to clear this checkout’s selection. Git authors, SSH keys and git push authentication are separate.",
            "doctor로 인증을 확인하세요. 마지막 명령은 계정이 alice-work와 다르면 멈춥니다. 이 저장소의 연결만 풀 때는 ghp unbind를 쓰세요. 커밋 작성자, SSH 키, git push 인증은 별도 설정입니다.",
          ),
        ],
      ],
      reference: "gh_auth_switch",
    },
    {
      slug: "github-pr-merge-checks",
      label: t("PR merge checks", "PR 머지 조건 확인"),
      title: t(
        "What’s blocking my GitHub pull request from merging?",
        "GitHub PR이 왜 머지되지 않을까?",
      ),
      description: t(
        "Run ghp ready 42 to check reviews, merge conflicts, open threads and CI in one read-only request. Replace 42 with your pull request number.",
        "ghp ready 42로 리뷰, 충돌, 미해결 댓글, CI를 한 번에 확인하세요. 42를 내 PR 번호로 바꾸면 됩니다. 실제 머지는 실행하지 않습니다.",
      ),
      steps: [
        [
          t("Start with the PR number", "PR 번호로 확인하기"),
          "ghp ready 42",
          t(
            "Run this inside the repo with a profile selected. Read status first. A blocked PR lists known reasons under blockers. For example, CI_FAILURE means the head checks failed.",
            "프로필을 연결한 저장소에서 실행하세요. 먼저 status를 봅니다. blocked라면 blockers에 이유가 나옵니다. CI_FAILURE는 최신 커밋의 검사 실패를 뜻해요.",
          ),
        ],
        [
          t("Which review is still open?", "어떤 리뷰가 남았지?"),
          "ghp pr 42 --review",
          t(
            "Look for unresolved review threads and changed files. If status is unknown, read unknown for missing evidence. A missing review or check result does not count as a pass.",
            "변경 파일과 해결되지 않은 리뷰 대화를 확인하세요. status가 unknown이면 unknown 목록에서 빠진 정보를 찾습니다. 결과가 없는 검사는 통과로 처리하지 않습니다.",
          ),
        ],
        [
          t("Did the branch change?", "그사이 커밋이 추가됐다면"),
          "gh pr checks 42\nghp ready 42",
          t(
            "The first command lists checks under your active gh login. Recheck headRefOid in the second result before acting. Even ready describes one commit. Repository rules can still prevent a merge.",
            "첫 명령은 gh 기본 계정으로 검사 목록을 보여줍니다. 두 번째 결과의 headRefOid가 검토한 커밋인지 확인하세요. ready여도 저장소 보호 규칙에 따라 머지가 제한될 수 있습니다.",
          ),
        ],
      ],
      reference: "gh_pr_checks",
    },
    {
      slug: "github-actions-failed-logs",
      label: t("Failed GitHub Actions runs", "GitHub Actions 실패 로그"),
      title: t(
        "How do I find the failed step in GitHub Actions?",
        "GitHub Actions에서 실패한 단계와 로그만 보려면?",
      ),
      description: t(
        "Use ghp ci to find the run ID, then ghp ci 123456 --summary to list failed jobs, steps and recognized errors as JSON. Replace 123456 with the run ID.",
        "ghp ci로 실행 ID를 찾고 ghp ci 123456 --summary로 실패한 작업과 단계, 인식된 오류를 JSON으로 확인하세요. 123456은 실행 ID로 바꿔주세요.",
      ),
      steps: [
        [
          t("Find the run ID", "실행 ID 찾기"),
          "ghp ci",
          t(
            "In a repo with a profile selected, this lists recent runs for your branch. Pick the run for the commit you’re debugging. The run ID is the number after /actions/runs/ in its GitHub URL.",
            "프로필을 연결한 저장소에서 현재 브랜치의 최근 실행 목록을 봅니다. 문제가 생긴 커밋을 찾으세요. GitHub 실행 주소에서 /actions/runs/ 다음 숫자가 실행 ID입니다.",
          ),
        ],
        [
          t("Wait for a running workflow", "아직 실행 중이라면"),
          "ghp ci 123456 --wait --summary",
          t(
            "Check conclusion even when the command exits successfully. The summary includes up to eight recognized diagnostics, such as command not found. An empty errors list does not prove the run passed.",
            "명령이 정상 종료해도 conclusion을 확인하세요. 요약에는 command not found 같은 진단이 최대 8개 나옵니다. errors가 비어 있어도 성공을 뜻하지는 않습니다.",
          ),
        ],
        [
          t("Read the failed logs", "원본 로그가 필요하면"),
          "ghp ci 123456",
          t(
            "If logsAvailable is false, ghplus could not fetch the log. Check access with ghp doctor. The GitHub CLI equivalent for failed logs is gh run view 123456 --log-failed under the active gh account. Check logs for secrets before sharing.",
            "logsAvailable이 false면 로그를 가져오지 못한 겁니다. ghp doctor로 인증을 확인하세요. gh 기본 계정으로 보려면 gh run view 123456 --log-failed를 쓰세요. 로그를 공유하기 전에는 민감한 값을 지우세요.",
          ),
        ],
      ],
      reference: "gh_run_view",
    },
  ];
}

export function pages(site: URL) {
  return languages.flatMap((lang) => {
    const base = new URL(home(lang), site);
    return [
      { url: base.href, title: lang === "ko" ? "ghplus 한국어" : "ghplus English" },
      ...guides(lang).map(({ slug, title }) => ({ url: new URL(slug + "/", base).href, title })),
    ];
  });
}
