const SERVER = "http://localhost:8080";

async function fetchComments() {
  const url = encodeURIComponent(location.href.split('#')[0]);
  const res = await fetch(`${SERVER}/api/comments?url=${url}`);
  return res.ok ? await res.json() : [];
}

async function postComment(content, selection = "") {
  const res = await fetch(`${SERVER}/api/comments`, {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({
      url: location.href.split('#')[0],
      content,
      author: "", // defaults to Anonymous
      selection
    })
  });
  return res.ok;
}

// Floating button
const btn = document.createElement("button");
btn.innerHTML = "💬";
btn.style.cssText = `
  position:fixed; bottom:20px; right:20px; z-index:999999;
  width:60px; height:60px; border-radius:50%; background:#000;
  color:#fff; font-size:28px; border:none; box-shadow:0 4px 20px rgba(0,0,0,0.3);
  cursor:pointer; transition:all 0.2s;
`;
document.body.appendChild(btn);

let panel;
btn.onclick = async () => {
  if (panel) { panel.remove(); panel = null; return; }

  panel = document.createElement("div");
  panel.style.cssText = `
    position:fixed; bottom:90px; right:20px; z-index:999999;
    width:360px; background:#fff; border-radius:12px; box-shadow:0 10px 40px rgba(0,0,0,0.2);
    padding:16px; font-family:system-ui; max-height:60vh; overflow:auto;
  `;

  const comments = await fetchComments();
  let html = `<h3 style="margin:0 0 12px;font-size:18px;">Buke comments on this page</h3>`;

  if (!(comments === null) && comments.length) {
    html += comments.map(c => `
      <div style="margin:12px 0;padding:12px;background:#f8f9fa;border-radius:8px;">
        <strong>${c.author}</strong> <small>${new Date(c.timestamp).toLocaleTimeString()}</small><br>
        ${c.selection ? `<small style="color:#666">on: “${c.selection.slice(0,60)}${c.selection.length>60?'...':''}”</small><br>` : ''}
        ${c.content}
      </div>
    `).join('');
  } else {
    html += `<p style="color:#666">No comments yet. Be the first!</p>`;
  }

  const selection = window.getSelection().toString().trim();
  html += `
    <textarea id="buke-input" placeholder="Write a comment... (select text first for inline)" 
      style="width:100%;height:80px;margin:12px 0;padding:8px;border:1px solid #ddd;border-radius:8px;"></textarea>
    <button id="buke-submit" style="width:100%;padding:12px;background:#000;color:#fff;border:none;border-radius:8px;">Post Comment</button>
  `;
  panel.innerHTML = html;
  document.body.appendChild(panel);

  document.getElementById("buke-submit").onclick = async () => {
    const input = document.getElementById("buke-input");
    if (!input.value.trim()) return;
    await postComment(input.value.trim(), selection);
    input.value = "";
    // refresh
    panel.remove();
    btn.click();
  };
};

// Live refresh: update comments without closing panel
setInterval(async () => {
  if (!panel) return;

  const oldInputValue = document.getElementById("buke-input")?.value || "";

  const comments = await fetchComments();
  let html = `<h3 style="margin:0 0 12px;font-size:18px;">Buke comments on this page</h3>`;

  if (comments.length) {
    html += comments.map(c => `
      <div style="margin:12px 0;padding:12px;background:#f8f9fa;border-radius:8px;">
        <strong>${c.author}</strong> <small>${new Date(c.timestamp).toLocaleTimeString()}</small><br>
        ${c.selection ? `<small style="color:#666">on: “${c.selection.slice(0,60)}${c.selection.length>60?'...':''}”</small><br>` : ''}
        ${c.content}
      </div>
    `).join('');
  } else {
    html += `<p style="color:#666">No comments yet. Be the first!</p>`;
  }

  html += `
    <textarea id="buke-input" placeholder="Write a comment... (select text first for inline)" 
      style="width:100%;height:80px;margin:12px 0;padding:8px;border:1px solid #ddd;border-radius:8px;">${oldInputValue}</textarea>
    <button id="buke-submit" style="width:100%;padding:12px;background:#000;color:#fff;border:none;border-radius:8px;">Post Comment</button>
  `;

  panel.innerHTML = html;

  // Re-attach submit handler
  document.getElementById("buke-submit").onclick = async () => {
    const input = document.getElementById("buke-input");
    if (!input.value.trim()) return;
    await postComment(input.value.trim(), selection);
    input.value = "";
    // refresh immediately after post
    setTimeout(() => {
      if (panel) btn.click(); // optional: close after successful post
    }, 400);
  };
}, 8000);
