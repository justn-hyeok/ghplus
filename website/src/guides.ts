export const maintainer = "justn-hyeok";
export const profile = "https://github.com/" + maintainer;
export const repo = profile + "/ghplus";
export const release = "v0.4.0";
export const source = repo + "/blob/" + release + "/";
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
        "With ghplus (ghp), save both logins in GitHub CLI and run ghp use in each repo. Unlike gh auth switch, this leaves the active gh account alone.",
        "GitHub CLI에 두 계정으로 로그인하고 ghplus의 ghp use로 저장소별 프로필을 지정하세요. gh auth switch와 달리 다른 터미널의 gh 기본 계정은 바뀌지 않습니다.",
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
      reference: "https://cli.github.com/manual/gh_auth_switch",
      implementation: "internal/profile/binding.go",
    },
    {
      slug: "github-pr-merge-checks",
      label: t("PR merge checks", "PR 머지 조건 확인"),
      title: t(
        "What’s blocking my GitHub pull request from merging?",
        "GitHub PR이 왜 머지되지 않을까?",
      ),
      description: t(
        "Use ghplus (ghp ready 42) to check reviews, merge conflicts, open threads and CI in one read-only request. Replace 42 with your pull request number.",
        "ghplus에서 ghp ready 42로 리뷰, 충돌, 미해결 댓글, CI를 한 번에 확인하세요. 42를 내 PR 번호로 바꾸면 됩니다. 실제 머지는 실행하지 않습니다.",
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
        [
          t("How much output reaches the agent?", "에이전트에 몇 토큰이 넘어갈까?"),
          "ghp pr 42 --json\nghp pr 42 --compact",
          t(
            "With 10 synthetic checks and one failure, compact output dropped from 261 to 49 tokens (o200k_base). Both commands called gh twice. Compact omits individual checks and reviews.",
            "합성 검사 10개 중 하나가 실패한 예시에서 261토큰이 49토큰으로 줄었습니다(o200k_base). gh는 둘 다 두 번 실행합니다. 축약하면 개별 검사와 리뷰는 빠집니다.",
          ),
        ],
      ],
      benchmark: true,
      reference: "https://cli.github.com/manual/gh_pr_checks",
      implementation: "internal/pr/review.go",
    },
    {
      slug: "github-actions-failed-logs",
      label: t("Failed GitHub Actions runs", "GitHub Actions 실패 로그"),
      title: t(
        "How do I find the failed step in GitHub Actions?",
        "GitHub Actions에서 실패한 단계와 로그만 보려면?",
      ),
      description: t(
        "In ghplus, use ghp ci to find the run ID, then ghp ci 123456 --summary to list failed jobs, steps and recognized errors as JSON. Replace 123456 with the run ID.",
        "ghplus에서 ghp ci로 실행 ID를 찾고 ghp ci 123456 --summary로 실패한 작업과 단계, 인식된 오류를 JSON으로 확인하세요. 123456은 실행 ID로 바꿔주세요.",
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
        [
          t("How much output reaches the agent?", "에이전트에 몇 토큰이 넘어갈까?"),
          "ghp ci 7 --json\nghp ci 7 --summary",
          t(
            "With 10 synthetic jobs and one failure, output dropped from 457 to 48 tokens (o200k_base). Summary skips successful jobs and reads failed logs, increasing gh calls from three to four.",
            "합성 작업 10개 중 하나가 실패한 예시에서 457토큰이 48토큰으로 줄었습니다(o200k_base). 성공한 작업은 빼고 실패 로그를 추가로 읽어서 gh 실행은 3회에서 4회로 늘어납니다.",
          ),
        ],
      ],
      benchmark: true,
      reference: "https://cli.github.com/manual/gh_run_view",
      implementation: "internal/ci/summary.go",
    },
    {
      slug: "git-worktree-github-accounts",
      label: t("Accounts per worktree", "워크트리별 계정 설정"),
      title: t(
        "Can two Git worktrees use different GitHub accounts?",
        "같은 저장소의 Git 워크트리마다 다른 GitHub 계정을 쓰려면?",
      ),
      description: t(
        "Yes. ghplus stores a separate GitHub CLI profile for each Git worktree. Run ghp use in each directory. This leaves SSH, commit authors and git push authentication alone.",
        "ghplus는 Git 워크트리마다 GitHub CLI 프로필을 따로 저장합니다. 각 폴더에서 ghp use로 지정하세요. SSH 키, 커밋 작성자와 git push 인증은 그대로입니다.",
      ),
      steps: [
        [
          t("Check the two worktrees", "두 작업 폴더를 확인하세요"),
          "git worktree list\nghp profile list",
          t(
            "This example uses an existing main checkout and a linked worktree at ../review. Register personal and work first. Replace the directory and example logins with yours.",
            "기본 저장소와 이미 연결된 ../review 워크트리를 예로 듭니다. personal과 work 프로필을 먼저 등록하세요. 경로와 예시 아이디는 본인 환경에 맞게 바꿔주세요.",
          ),
        ],
        [
          t("Select a different profile in each directory", "폴더마다 프로필 지정하기"),
          "ghp use personal\n(cd ../review && ghp use work && ghp whoami)\nghp whoami",
          t(
            "The parentheses run the second selection in a subshell. In our offline test with two sample profiles, the review directory printed work → github.com/alice-work. Back in the first checkout, we got personal → github.com/alice.",
            "괄호 안에서만 폴더를 옮깁니다. 예시 프로필 두 개로 오프라인에서 실행했을 때 review에서는 work → github.com/alice-work, 원래 폴더에서는 personal → github.com/alice가 나왔습니다.",
          ),
        ],
        [
          t("Where does the choice live?", "어디에 저장되나요?"),
          "git rev-parse --git-path ghplus-profile\n(cd ../review && git rev-parse --git-path ghplus-profile)",
          t(
            "The two paths differ. Each file records an alias and expected login. A shared .ghplus file can suggest a profile but cannot activate one. Run ghp unbind in a checkout to remove its selection.",
            "두 경로가 다릅니다. 각 파일에는 프로필 이름과 예상 아이디가 들어갑니다. 공유된 .ghplus 파일은 프로필을 제안할 수만 있습니다. 현재 폴더의 연결을 해제하려면 ghp unbind를 실행하세요.",
          ),
        ],
        [
          t("Test the wrong account safely", "다른 계정으로 실행하면?"),
          "ghp --expect-login alice-work whoami --json",
          t(
            "Run this in the personal checkout. With the sample logins it exits with LOGIN_MISMATCH on stderr. This checks the saved mapping offline. Use ghp doctor to verify live authentication.",
            "개인 저장소에서 이 명령을 실행하면 예시 기준으로 표준 오류에 LOGIN_MISMATCH가 나옵니다. 로컬 설정만 확인하는 예시입니다. 실제 인증 상태는 ghp doctor로 확인하세요.",
          ),
        ],
      ],
      reference: "https://git-scm.com/docs/git-worktree",
      implementation: "internal/profile/binding.go",
    },
    {
      slug: "read-only-github-mcp",
      label: t("Read-only GitHub MCP", "읽기 전용 GitHub MCP"),
      title: t(
        "How can an AI agent check GitHub PRs without write tools?",
        "AI 에이전트에 GitHub PR 조회 도구만 연결하려면?",
      ),
      description: t(
        "Run ghplus mcp in the checkout with a local stdio MCP client. The ghplus server exposes read-only tools for pull requests, Actions and account checks.",
        "로컬 stdio를 지원하는 MCP 클라이언트에서 ghplus mcp를 실행하세요. ghplus는 PR, GitHub Actions, 계정 확인용 읽기 도구만 제공합니다.",
      ),
      steps: [
        [
          t("Check the profile in your repo", "저장소에서 계정 확인하기"),
          "ghp whoami\nghp doctor",
          t(
            "Start the client in this directory or set its working directory here. The server uses GitHub CLI credentials and opens no network listener. Online queries still contact GitHub.",
            "이 폴더에서 클라이언트를 열거나 작업 경로를 이곳으로 지정하세요. 서버는 gh 인증을 사용하고 수신 포트를 열지 않습니다. 온라인 조회 시에는 GitHub에 접속합니다.",
          ),
        ],
        [
          t("Pin a profile for the session", "세션에서 쓸 프로필 고정하기"),
          JSON.stringify(
            { mcpServers: { ghplus: { command: "ghplus", args: ["--profile", "work", "mcp"] } } },
            null,
            2,
          ),
          t(
            "This JSON is for clients using mcpServers. Replace work with a registered alias. Calls cannot change that profile. If the client only accepts a remote URL, this local configuration will not work.",
            "mcpServers 설정을 쓰는 클라이언트용 예시입니다. work를 등록한 프로필 이름으로 바꾸세요. 개별 호출에서 프로필을 바꿀 수 없습니다. 원격 URL만 받는 클라이언트에는 이 설정이 맞지 않습니다.",
          ),
        ],
        [
          t("Check PR 42", "PR 42번 조회하기"),
          JSON.stringify({ name: "ghplus_ready", arguments: { number: 42 } }, null, 2),
          t(
            "These are MCP tools/call parameters. Ask for ghplus_whoami first to confirm the profile, then check blockers with ghplus_ready. This tool cannot merge a PR. Other tools the agent has, including shell access, retain their own permissions.",
            "MCP tools/call에 넘기는 값입니다. ghplus_whoami로 프로필을 먼저 확인하고 ghplus_ready로 머지 차단 원인을 조회하세요. 이 도구로는 머지할 수 없습니다. 셸 등 에이전트가 별도로 가진 권한은 그대로입니다.",
          ),
        ],
      ],
      reference: "https://modelcontextprotocol.io/specification/2025-06-18/basic/transports",
      implementation: "internal/agent/mcp.go",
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
