const $ = (selector) => document.querySelector(selector);
const notice = $("#notice");

async function api(path, options) {
  const response = await fetch(path, { headers: { "Content-Type": "application/json" }, ...options });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(payload.error || `请求失败（${response.status}）`);
  return payload;
}

function setNotice(text, error = false) {
  notice.textContent = text;
  notice.style.color = error ? "#b42318" : "#0e6b42";
}

function log(text) {
  const el = $("#log");
  el.textContent += text + "\n";
  el.scrollTop = el.scrollHeight;
}

function optionList(select, items, labelFn) {
  select.replaceChildren();
  items.forEach((item) => select.add(new Option(labelFn(item), item.id)));
}

async function refreshSpecimens() {
  const specimens = await api("/api/specimens");
  const selected = $("#specimen").value;
  optionList($("#specimen"), specimens || [], (s) => `${s.id.slice(0, 8)} · ${s.station || s.researcher} [${s.status}]`);
  $("#specimen").value = selected;
  await loadKeys();
}

async function loadKeys() {
  const keys = await api("/api/keys");
  optionList($("#key"), keys || [], (k) => `${k.name} · ${k.group}`);
  setNotice(`已加载 ${($("#specimen").options.length - 1)} 个样本。`);
}

async function loadEvidence() {
  const id = $("#specimen").value;
  const box = $("#evidence");
  if (!id) { box.innerHTML = '<p class="hint">选择样本后显示证据。</p>'; return; }
  try {
    const candidates = await api(`/api/specimens/${id}/candidates`);
    box.replaceChildren();
    if (!candidates || !candidates.length) { box.append(Object.assign(document.createElement("p"), { className: "hint", textContent: "该样本尚无候选。点击「推断候选」。" })); return; }
    optionList($("#candidate"), candidates, (c) => `${c.taxon} [${c.status}]`);
    candidates.forEach((c) => {
      const card = document.createElement("div");
      card.className = "card";
      const title = document.createElement("h3");
      title.textContent = `${c.taxon} · ${c.status}`;
      const meta = document.createElement("p");
      meta.className = "meta";
      meta.textContent = `支持特征 ${c.support_count ?? 0} 个 · 排除特征 ${c.exclude_count ?? 0} 个 · 得分 ${c.score ?? "—"}`;
      card.append(title, meta);
      box.append(card);
    });
  } catch (error) { box.innerHTML = `<p class="error">${error.message}</p>`; }
}

async function createSpecimen() {
  try {
    const keyId = $("#key").value;
    const specimen = await api("/api/specimens", {
      method: "POST",
      body: JSON.stringify({
        researcher: $("#researcher").value.trim(),
        station: $("#station").value.trim(),
        sample_desc: $("#sample-desc").value.trim(),
        images: [$("#image-ref").value.trim() || "sha256:img-demo"],
        key_id: keyId || undefined,
      }),
    });
    await refreshSpecimens();
    $("#specimen").value = specimen.id;
    await loadEvidence();
    setNotice(`样本已创建：${specimen.id.slice(0, 8)}`);
    log(`样本创建 OK: ${specimen.id}`);
  } catch (error) { setNotice(error.message, true); log("样本创建失败: " + error.message); }
}

async function addFeature() {
  const id = $("#specimen").value;
  if (!id) { setNotice("请先选择样本", true); return; }
  try {
    const feature = await api(`/api/specimens/${id}/features`, {
      method: "POST",
      body: JSON.stringify({ kind: $("#feature-kind").value, label: $("#feature-label").value.trim(), key_id: $("#key").value || undefined }),
    });
    const value = Number($("#measure-value").value);
    if (Number.isFinite(value)) {
      await api(`/api/features/${feature.id}/measurements`, {
        method: "POST",
        body: JSON.stringify({ value, unit: "µm", measurer: $("#researcher").value.trim() || "dr.chen" }),
      });
    }
    await loadEvidence();
    setNotice(`特征已添加：${feature.label}`);
    log(`特征添加 OK: ${feature.label}`);
  } catch (error) { setNotice(error.message, true); log("特征添加失败: " + error.message); }
}

async function infer() {
  const id = $("#specimen").value;
  const keyId = $("#key").value;
  if (!id || !keyId) { setNotice("请选择样本与分类键", true); return; }
  try {
    await api(`/api/specimens/${id}/infer`, { method: "POST", body: JSON.stringify({ key_id: keyId }) });
    await loadEvidence();
    setNotice("候选推断完成。");
    log("候选推断 OK");
  } catch (error) { setNotice(error.message, true); log("推断失败: " + error.message); }
}

async function review() {
  const id = $("#candidate").value;
  if (!id) { setNotice("请先推断并选择候选", true); return; }
  try {
    const result = await api(`/api/candidates/${id}/review`, {
      method: "POST",
      body: JSON.stringify({ verdict: $("#verdict").value, reason: $("#reason").value.trim(), by: $("#reviewer").value.trim() }),
    });
    await loadEvidence();
    setNotice(`复核已提交：${result.dispute_id ? "生成争议，待第三方裁定" : "已记录"}`);
    log(`复核提交 OK${result.dispute_id ? "（争议 " + result.dispute_id.slice(0, 8) + "）" : ""}`);
  } catch (error) { setNotice(error.message, true); log("复核失败: " + error.message); }
}

async function publish() {
  const id = $("#specimen").value;
  if (!id) { setNotice("请先选择样本", true); return; }
  try {
    const conclusion = await api(`/api/specimens/${id}/conclusion`, { method: "POST", body: "{}" });
    await api(`/api/conclusions/${conclusion.id}/publish`, { method: "POST", body: "{}" });
    await loadEvidence();
    setNotice("结论已发布并冻结证据快照。");
    log(`结论发布 OK: ${conclusion.id}`);
  } catch (error) { setNotice(error.message, true); log("发布失败: " + error.message); }
}

async function seal() {
  const id = $("#specimen").value;
  if (!id) { setNotice("请先选择样本", true); return; }
  try {
    await api(`/api/specimens/${id}/seal`, { method: "POST", body: "{}" });
    await refreshSpecimens();
    setNotice("样本已封存。");
    log("样本封存 OK");
  } catch (error) { setNotice(error.message, true); log("封存失败: " + error.message); }
}

$("#create").addEventListener("click", createSpecimen);
$("#refresh").addEventListener("click", () => refreshSpecimens().catch((e) => setNotice(e.message, true)));
$("#add-feature").addEventListener("click", addFeature);
$("#infer").addEventListener("click", infer);
$("#review").addEventListener("click", review);
$("#publish").addEventListener("click", publish);
$("#seal").addEventListener("click", seal);
$("#specimen").addEventListener("change", loadEvidence);

refreshSpecimens().catch((error) => setNotice(error.message, true));
