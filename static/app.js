const markdownInput = document.querySelector('#markdown');
const slackOutput = document.querySelector('#slack');
const preview = document.querySelector('#preview');
const statusText = document.querySelector('#status');
const copyButton = document.querySelector('#copy');
const sampleButton = document.querySelector('#sample');
const previewTab = document.querySelector('#preview-tab');
const mrkdwnTab = document.querySelector('#mrkdwn-tab');

const sample = `# Weekly launch update

> Ship notes for the team

- Released **Markdown to Slack** converter
- Fixed _copy button_ behavior
- Review [deployment notes](https://example.com/deploy)
- [x] Add tests
- [ ] Polish edge cases

| Area | Owner | Status |
| --- | --- | --- |
| API | Ken | Done |
| Frontend | Sam | In progress |

\`inline code\` stays intact.

\`\`\`
go test ./...
\`\`\``;

let debounce;
let copyReset;

async function convert() {
  const markdown = markdownInput.value;
  statusText.textContent = 'Converting...';

  try {
    const response = await fetch('/api/convert', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ markdown }),
    });

    if (!response.ok) {
      throw new Error(await response.text());
    }

    const result = await response.json();
    slackOutput.value = result.slack;
    preview.innerHTML = result.htmlPreview || '<p class="empty">Converted Slack preview appears here.</p>';
    statusText.textContent = markdown.trim() ? 'Converted' : 'Ready';
  } catch (error) {
    statusText.textContent = 'Conversion failed';
    preview.innerHTML = '<p class="empty">Could not convert that Markdown.</p>';
    console.error(error);
  }
}

function scheduleConvert() {
  clearTimeout(debounce);
  debounce = setTimeout(convert, 140);
}

async function copySlack() {
  if (!slackOutput.value) {
    statusText.textContent = 'Nothing to copy';
    return;
  }

  await navigator.clipboard.writeText(slackOutput.value);
  clearTimeout(copyReset);
  copyButton.textContent = 'Copied';
  copyButton.classList.add('copied');
  statusText.textContent = 'Copied Slack mrkdwn';

  copyReset = setTimeout(() => {
    copyButton.textContent = 'Copy';
    copyButton.classList.remove('copied');
  }, 3000);
}

function showPreview() {
  preview.classList.remove('hidden');
  slackOutput.classList.add('hidden');
  previewTab.classList.add('active');
  mrkdwnTab.classList.remove('active');
  previewTab.setAttribute('aria-selected', 'true');
  mrkdwnTab.setAttribute('aria-selected', 'false');
}

function showMrkdwn() {
  preview.classList.add('hidden');
  slackOutput.classList.remove('hidden');
  mrkdwnTab.classList.add('active');
  previewTab.classList.remove('active');
  mrkdwnTab.setAttribute('aria-selected', 'true');
  previewTab.setAttribute('aria-selected', 'false');
}

markdownInput.addEventListener('input', scheduleConvert);
copyButton.addEventListener('click', copySlack);
sampleButton.addEventListener('click', () => {
  markdownInput.value = sample;
  convert();
});
previewTab.addEventListener('click', showPreview);
mrkdwnTab.addEventListener('click', showMrkdwn);

markdownInput.value = sample;
convert();
