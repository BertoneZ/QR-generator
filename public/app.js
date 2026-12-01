const STORAGE_KEY = "qrstudio_dynamic_qrs_v1";

const form = document.querySelector("#qr-form");
const modeTabs = [...document.querySelectorAll(".type-tab")];
const panels = [...document.querySelectorAll(".mode-panel")];
const statusMessage = document.querySelector("#status-message");
const generateButton = document.querySelector("#generate-button");
const canvas = document.querySelector("#qr-canvas");
const placeholder = document.querySelector("#qr-placeholder");
const downloadButton = document.querySelector("#download-button");
const previewTitle = document.querySelector("#preview-title");
const previewSubtitle = document.querySelector("#preview-subtitle");
const previewCaption = document.querySelector("#preview-caption");
const sharedLink = document.querySelector("#shared-link");
const fileInput = document.querySelector("#file-input");
const fileLabel = document.querySelector("#file-label");
const dropzone = document.querySelector("#dropzone");

const dynamicOption = document.querySelector("#dynamic-option");
const dynamicCheckbox = document.querySelector("#dynamic-checkbox");
const dynamicFields = document.querySelector("#dynamic-fields");
const dynamicTitleInput = document.querySelector("#dynamic-title");

const editBackupBox = document.querySelector("#edit-backup-box");
const copyManageLinkBtn = document.querySelector("#copy-manage-link-btn");

const savedEmpty = document.querySelector("#saved-empty");
const savedList = document.querySelector("#saved-list");
const toggleImportBtn = document.querySelector("#toggle-import-btn");
const importForm = document.querySelector("#import-form");
const importInput = document.querySelector("#import-input");
const importFeedback = document.querySelector("#import-feedback");

const editPanel = document.querySelector("#edit-panel");
const editPanelHeading = document.querySelector("#edit-panel-heading");
const editPanelShortURL = document.querySelector("#edit-panel-shorturl");
const cancelEditBtn = document.querySelector("#cancel-edit-btn");
const updateForm = document.querySelector("#update-qr-form");
const updateTitleInput = document.querySelector("#update-title");
const updateTabFile = document.querySelector("#update-tab-file");
const updateTabLink = document.querySelector("#update-tab-link");
const updateFileGroup = document.querySelector("#update-file-group");
const updateLinkGroup = document.querySelector("#update-link-group");
const updateFileInput = document.querySelector("#update-file-input");
const updateLinkInput = document.querySelector("#update-link-input");
const saveUpdateBtn = document.querySelector("#save-update-btn");
const updateStatus = document.querySelector("#update-status");

let activeMode = "link";
let qrGenerated = false;
let currentDownloadName = "mi-codigo-qr.png";
let currentManageLink = "";
let currentPreviewSlug = "";
let editingItem = null;
let updateMode = "file";

function loadSavedQRs() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    const parsed = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function saveQRs(items) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items));
  } catch {
    // Ignorar errores de almacenamiento privado lleno
  }
}

function upsertSavedQR(entry) {
  const items = loadSavedQRs();
  const idx = items.findIndex((item) => item.slug === entry.slug);
  if (idx >= 0) {
    items[idx] = { ...items[idx], ...entry, editToken: entry.editToken || items[idx].editToken };
  } else {
    items.unshift(entry);
  }
  saveQRs(items);
  renderSavedQRs();
}

function removeSavedQR(slug) {
  const items = loadSavedQRs().filter((item) => item.slug !== slug);
  saveQRs(items);
  renderSavedQRs();
}

function buildManageLink(slug, editToken) {
  return `${window.location.origin}/#edit=${encodeURIComponent(slug)}:${encodeURIComponent(editToken)}`;
}

function supportsDynamicMode(mode) {
  return mode === "link" || mode === "file";
}

function syncDynamicVisibility() {
  const available = supportsDynamicMode(activeMode);
  dynamicOption.hidden = !available;
  dynamicOption.classList.toggle("hidden", !available);
  dynamicFields.hidden = !dynamicCheckbox.checked;
}

function resetPreview() {
  const ctx = canvas.getContext("2d");
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  canvas.hidden = true;
  placeholder.hidden = false;
  downloadButton.disabled = true;
  qrGenerated = false;
  currentDownloadName = "mi-codigo-qr.png";
  currentManageLink = "";
  currentPreviewSlug = "";

  previewTitle.textContent = "Tu código QR";
  previewSubtitle.textContent = "La vista previa aparecerá aquí.";
  previewCaption.textContent = "Personalizado para escanear fácilmente";

  sharedLink.hidden = true;
  sharedLink.classList.add("hidden");
  sharedLink.removeAttribute("href");
  sharedLink.textContent = "";

  editBackupBox.hidden = true;
  editBackupBox.classList.add("hidden");
}

function setMode(mode) {
  if (mode === activeMode) {
    return;
  }
  activeMode = mode;
  modeTabs.forEach((tab) => {
    const selected = tab.dataset.mode === mode;
    tab.classList.toggle("active", selected);
    tab.setAttribute("aria-selected", String(selected));
  });
  panels.forEach((panel) => {
    const selected = panel.dataset.panel === mode;
    panel.hidden = !selected;
    panel.querySelectorAll("input, textarea, select").forEach((input) => {
      input.disabled = !selected;
      input.required = selected && input.id !== "wifi-password" && input.id !== "wifi-hidden";
      if (!selected) {
        if (input.type === "checkbox") {
          input.checked = false;
        } else if (input.tagName === "SELECT") {
          input.selectedIndex = 0;
        } else {
          input.value = "";
        }
      }
    });
  });
  fileLabel.textContent = "Haz clic para elegir un archivo";
  dynamicTitleInput.value = "";
  statusMessage.textContent = "";
  statusMessage.classList.remove("success");
  if (mode === "file") {
    fileInput.required = true;
    fileInput.disabled = false;
  }
  syncDynamicVisibility();
  resetPreview();
}

modeTabs.forEach((tab) => tab.addEventListener("click", () => setMode(tab.dataset.mode)));
dynamicCheckbox.addEventListener("change", syncDynamicVisibility);

fileInput.addEventListener("change", () => {
  const file = fileInput.files[0];
  fileLabel.textContent = file ? file.name : "Haz clic para elegir un archivo";
});

["dragenter", "dragover"].forEach((eventName) => {
  dropzone.addEventListener(eventName, (event) => {
    event.preventDefault();
    dropzone.classList.add("drag-over");
  });
});
["dragleave", "drop"].forEach((eventName) => {
  dropzone.addEventListener(eventName, (event) => {
    event.preventDefault();
    dropzone.classList.remove("drag-over");
  });
});
dropzone.addEventListener("drop", (event) => {
  const [file] = event.dataTransfer.files;
  if (file) {
    const transfer = new DataTransfer();
    transfer.items.add(file);
    fileInput.files = transfer.files;
    fileLabel.textContent = file.name;
  }
});

function wifiPayload() {
  const ssid = document.querySelector("#wifi-name").value.trim();
  const password = document.querySelector("#wifi-password").value;
  const security = document.querySelector("#wifi-security").value;
  const hidden = document.querySelector("#wifi-hidden").checked;
  const escapeValue = (value) => value.replace(/([\\;,:"])/g, "\\$1");

  if (!ssid) {
    throw new Error("Escribe el nombre de la red Wi-Fi.");
  }
  if (security !== "nopass" && !password) {
    throw new Error("Escribe la contraseña de la red Wi-Fi.");
  }
  return `WIFI:T:${security};S:${escapeValue(ssid)};P:${escapeValue(password)};H:${hidden ? "true" : "false"};;`;
}

function validateLinkValue(raw) {
  let parsed;
  try {
    parsed = new URL(raw.trim());
  } catch {
    throw new Error("Escribe un enlace válido que comience con https:// o http://.");
  }
  if (!["http:", "https:"].includes(parsed.protocol)) {
    throw new Error("El enlace debe comenzar con https:// o http://.");
  }
  return parsed.href;
}

function validateFileSize(file) {
  if (!file) {
    throw new Error("Elige una foto, PDF o archivo para subir.");
  }
  if (file.size > 15 * 1024 * 1024) {
    throw new Error("El archivo supera el límite de 15 MB.");
  }
}

async function renderQRCanvas(value, options = {}) {
  const qrResponse = await fetch("/api/qr", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value }),
  });
  if (!qrResponse.ok) {
    const error = await qrResponse.json().catch(() => ({}));
    throw new Error(error.error || "No se pudo generar la imagen del código QR.");
  }
  const qrImage = await createImageBitmap(await qrResponse.blob());
  canvas.width = qrImage.width;
  canvas.height = qrImage.height;
  canvas.getContext("2d").drawImage(qrImage, 0, 0);
  qrImage.close();

  canvas.hidden = false;
  placeholder.hidden = true;
  downloadButton.disabled = false;
  qrGenerated = true;

  previewTitle.textContent = options.title || "Tu código QR";
  previewSubtitle.textContent = options.isDynamic ? "Este QR no cambia aunque actualices su destino." : "Código QR estático listo para compartir.";
  previewCaption.textContent = options.caption || "Personalizado para escanear fácilmente";

  if (options.link) {
    sharedLink.hidden = false;
    sharedLink.classList.remove("hidden");
    sharedLink.href = options.link;
    sharedLink.textContent = options.link;
  } else {
    sharedLink.hidden = true;
    sharedLink.classList.add("hidden");
  }

  if (options.manageLink) {
    currentManageLink = options.manageLink;
    editBackupBox.hidden = false;
    editBackupBox.classList.remove("hidden");
  } else {
    currentManageLink = "";
    editBackupBox.hidden = true;
    editBackupBox.classList.add("hidden");
  }

  currentDownloadName = options.downloadName || "mi-codigo-qr.png";
  currentPreviewSlug = options.slug || "";
}

async function createDynamicQR() {
  const title = dynamicTitleInput.value.trim();

  if (activeMode === "link") {
    const targetUrl = validateLinkValue(document.querySelector("#link-input").value);
    const resp = await fetch("/api/links", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title, targetUrl }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      throw new Error(data.error || "No se pudo crear el código QR dinámico.");
    }
    return data;
  }

  const file = fileInput.files[0];
  validateFileSize(file);
  const body = new FormData();
  body.append("file", file);
  if (title) {
    body.append("title", title);
  }
  const resp = await fetch("/api/links", { method: "POST", body });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.error || "No se pudo subir el archivo para el código QR dinámico.");
  }
  return data;
}

async function getStaticPayload() {
  if (activeMode === "link") {
    const href = validateLinkValue(document.querySelector("#link-input").value);
    return { value: href, caption: "Escanea para abrir el enlace", link: href };
  }
  if (activeMode === "text") {
    const value = document.querySelector("#text-input").value.trim();
    if (!value) {
      throw new Error("Escribe un texto para generar el código QR.");
    }
    return { value, caption: "Escanea para leer el texto" };
  }
  if (activeMode === "wifi") {
    return { value: wifiPayload(), caption: "Escanea para conectarte a la red Wi-Fi" };
  }

  const file = fileInput.files[0];
  validateFileSize(file);
  const body = new FormData();
  body.append("file", file);
  const response = await fetch("/api/upload", { method: "POST", body });
  const result = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(result.error || "No se pudo subir el archivo. Inténtalo de nuevo.");
  }
  return { value: result.url, caption: "Escanea para abrir tu archivo", link: result.url };
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  statusMessage.textContent = "";
  statusMessage.classList.remove("success");
  generateButton.disabled = true;
  generateButton.querySelector("span:first-child").textContent = activeMode === "file" ? "Subiendo archivo..." : "Generando...";

  try {
    const useDynamic = supportsDynamicMode(activeMode) && dynamicCheckbox.checked;

    if (useDynamic) {
      const created = await createDynamicQR();
      const manageLink = buildManageLink(created.slug, created.editToken);
      upsertSavedQR({
        slug: created.slug,
        title: created.title || `QR ${created.slug}`,
        contentType: created.contentType,
        shortUrl: created.shortUrl,
        targetUrl: created.targetUrl,
        editToken: created.editToken,
        updatedAt: created.updatedAt,
      });

      await renderQRCanvas(created.shortUrl, {
        slug: created.slug,
        title: created.title || `QR #${created.slug}`,
        isDynamic: true,
        caption: "QR dinámico · Puedes actualizar su contenido cuando quieras",
        link: created.shortUrl,
        manageLink,
        downloadName: `qr-${created.slug}.png`,
      });

      statusMessage.textContent = "QR dinámico creado y guardado en 'Mis códigos QR editables'.";
      statusMessage.classList.add("success");
    } else {
      const payload = await getStaticPayload();
      await renderQRCanvas(payload.value, {
        title: "Tu código QR",
        isDynamic: false,
        caption: payload.caption,
        link: payload.link,
        downloadName: "mi-codigo-qr.png",
      });
      if (payload.link && activeMode === "file") {
        statusMessage.textContent = "Archivo subido y código QR estático listo.";
        statusMessage.classList.add("success");
      }
    }
  } catch (error) {
    statusMessage.textContent = error.message || "Ocurrió un error al generar el código QR.";
  } finally {
    generateButton.disabled = false;
    generateButton.querySelector("span:first-child").textContent = "Generar nuevo código QR";
  }
});

copyManageLinkBtn.addEventListener("click", async () => {
  if (!currentManageLink) return;
  try {
    await navigator.clipboard.writeText(currentManageLink);
    const original = copyManageLinkBtn.textContent;
    copyManageLinkBtn.textContent = "¡Link copiado!";
    setTimeout(() => {
      copyManageLinkBtn.textContent = original;
    }, 1800);
  } catch {
    window.prompt("Copia este link privado de edición:", currentManageLink);
  }
});

downloadButton.addEventListener("click", () => {
  if (!qrGenerated) return;
  const link = document.createElement("a");
  link.download = currentDownloadName;
  link.href = canvas.toDataURL("image/png");
  link.click();
});

function setUpdateMode(mode) {
  updateMode = mode;
  updateTabFile.classList.toggle("active", mode === "file");
  updateTabLink.classList.toggle("active", mode === "link");
  updateFileGroup.hidden = mode !== "file";
  updateFileGroup.classList.toggle("hidden", mode !== "file");
  updateLinkGroup.hidden = mode !== "link";
  updateLinkGroup.classList.toggle("hidden", mode !== "link");
}

updateTabFile.addEventListener("click", () => setUpdateMode("file"));
updateTabLink.addEventListener("click", () => setUpdateMode("link"));

function openEditPanel(item) {
  editingItem = item;
  editPanel.hidden = false;
  editPanel.classList.remove("hidden");
  editPanelHeading.textContent = `Actualizar "${item.title || item.slug}"`;
  editPanelShortURL.textContent = `El QR impreso (${item.shortUrl}) seguirá siendo exactamente el mismo.`;
  updateTitleInput.value = item.title || "";
  updateFileInput.value = "";
  updateLinkInput.value = item.contentType === "link" ? item.targetUrl : "";
  updateStatus.textContent = "";
  updateStatus.classList.remove("success");
  setUpdateMode(item.contentType === "link" ? "link" : "file");
  editPanel.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

cancelEditBtn.addEventListener("click", () => {
  editingItem = null;
  editPanel.hidden = true;
  editPanel.classList.add("hidden");
});

updateForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!editingItem) return;

  updateStatus.textContent = "";
  updateStatus.classList.remove("success");
  saveUpdateBtn.disabled = true;
  saveUpdateBtn.textContent = "Actualizando...";

  try {
    const headers = { "X-Edit-Token": editingItem.editToken };
    const newTitle = updateTitleInput.value.trim();
    let resp;

    if (updateMode === "file") {
      const file = updateFileInput.files[0];
      validateFileSize(file);
      const body = new FormData();
      body.append("file", file);
      if (newTitle) {
        body.append("title", newTitle);
      }
      resp = await fetch(`/api/links/${encodeURIComponent(editingItem.slug)}`, {
        method: "PUT",
        headers,
        body,
      });
    } else {
      const targetUrl = validateLinkValue(updateLinkInput.value);
      headers["Content-Type"] = "application/json";
      resp = await fetch(`/api/links/${encodeURIComponent(editingItem.slug)}`, {
        method: "PUT",
        headers,
        body: JSON.stringify({ title: newTitle, targetUrl }),
      });
    }

    const updated = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      throw new Error(updated.error || "No se pudo actualizar el código QR.");
    }

    const merged = {
      slug: updated.slug,
      title: updated.title || `QR ${updated.slug}`,
      contentType: updated.contentType,
      shortUrl: updated.shortUrl,
      targetUrl: updated.targetUrl,
      editToken: editingItem.editToken,
      updatedAt: updated.updatedAt,
    };
    editingItem = merged;
    upsertSavedQR(merged);

    await renderQRCanvas(merged.shortUrl, {
      slug: merged.slug,
      title: merged.title,
      isDynamic: true,
      caption: "¡Contenido actualizado! El QR sigue siendo el mismo",
      link: merged.shortUrl,
      manageLink: buildManageLink(merged.slug, merged.editToken),
      downloadName: `qr-${merged.slug}.png`,
    });

    updateStatus.textContent = "¡Listo! Quien escanee el QR existente verá el contenido nuevo al instante.";
    updateStatus.classList.add("success");
  } catch (error) {
    updateStatus.textContent = error.message || "Error al guardar los cambios.";
  } finally {
    saveUpdateBtn.disabled = false;
    saveUpdateBtn.textContent = "Guardar cambios (mismo QR)";
  }
});

function renderSavedQRs() {
  const items = loadSavedQRs();
  if (items.length === 0) {
    savedEmpty.hidden = false;
    savedList.hidden = true;
    savedList.innerHTML = "";
    return;
  }

  savedEmpty.hidden = true;
  savedList.hidden = false;
  savedList.innerHTML = "";

  items.forEach((item) => {
    const row = document.createElement("div");
    row.className = "saved-item";

    const meta = document.createElement("div");
    meta.className = "saved-meta";

    const titleRow = document.createElement("div");
    titleRow.className = "saved-title-row";

    const titleEl = document.createElement("span");
    titleEl.className = "saved-title";
    titleEl.textContent = item.title || `QR ${item.slug}`;

    const badge = document.createElement("span");
    badge.className = "saved-type";
    badge.textContent = item.contentType === "file" ? "Archivo" : "Enlace";

    titleRow.append(titleEl, badge);

    const urls = document.createElement("div");
    urls.className = "saved-urls";
    const shortAnchor = document.createElement("a");
    shortAnchor.href = item.shortUrl;
    shortAnchor.target = "_blank";
    shortAnchor.rel = "noopener noreferrer";
    shortAnchor.textContent = item.shortUrl;
    urls.append(shortAnchor, document.createTextNode(` → ${item.targetUrl}`));

    meta.append(titleRow, urls);

    const actions = document.createElement("div");
    actions.className = "saved-actions";

    const viewBtn = document.createElement("button");
    viewBtn.type = "button";
    viewBtn.className = "item-btn";
    viewBtn.textContent = "Ver QR";
    viewBtn.addEventListener("click", async () => {
      await renderQRCanvas(item.shortUrl, {
        slug: item.slug,
        title: item.title || `QR #${item.slug}`,
        isDynamic: true,
        caption: "QR dinámico guardado",
        link: item.shortUrl,
        manageLink: buildManageLink(item.slug, item.editToken),
        downloadName: `qr-${item.slug}.png`,
      });
      canvas.scrollIntoView({ behavior: "smooth", block: "center" });
    });

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "item-btn primary";
    editBtn.textContent = "Actualizar contenido";
    editBtn.addEventListener("click", () => openEditPanel(item));

    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "item-btn";
    copyBtn.textContent = "Copiar clave";
    copyBtn.addEventListener("click", async () => {
      const link = buildManageLink(item.slug, item.editToken);
      try {
        await navigator.clipboard.writeText(link);
        copyBtn.textContent = "¡Copiado!";
        setTimeout(() => {
          copyBtn.textContent = "Copiar clave";
        }, 1500);
      } catch {
        window.prompt("Copia este link privado de edición:", link);
      }
    });

    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "item-btn danger";
    deleteBtn.textContent = "Eliminar";
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm(`¿Eliminar "${item.title || item.slug}"? El código QR impreso dejará de funcionar.`)) {
        return;
      }
      const resp = await fetch(`/api/links/${encodeURIComponent(item.slug)}`, {
        method: "DELETE",
        headers: { "X-Edit-Token": item.editToken },
      });
      if (resp.ok || resp.status === 404) {
        if (editingItem && editingItem.slug === item.slug) {
          cancelEditBtn.click();
        }
        if (currentPreviewSlug === item.slug) {
          resetPreview();
        }
        removeSavedQR(item.slug);
      } else {
        const err = await resp.json().catch(() => ({}));
        window.alert(err.error || "No se pudo eliminar el código QR.");
      }
    });

    actions.append(viewBtn, editBtn, copyBtn, deleteBtn);
    row.append(meta, actions);
    savedList.appendChild(row);
  });
}

function parseManageCredentials(raw) {
  const trimmed = raw.trim();
  const hashIndex = trimmed.indexOf("#edit=");
  const tokenPart = hashIndex >= 0 ? trimmed.slice(hashIndex + 6) : trimmed.replace(/^edit=/i, "");
  const sep = tokenPart.indexOf(":");
  if (sep <= 0) {
    return null;
  }
  const slug = decodeURIComponent(tokenPart.slice(0, sep)).trim();
  const editToken = decodeURIComponent(tokenPart.slice(sep + 1)).trim();
  if (!slug || !editToken) {
    return null;
  }
  return { slug, editToken };
}

async function importByCredentials(slug, editToken) {
  const resp = await fetch(`/api/links/${encodeURIComponent(slug)}`, {
    headers: { "X-Edit-Token": editToken },
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.error || "No se pudo verificar el código QR con esa clave.");
  }
  const entry = {
    slug: data.slug,
    title: data.title || `QR ${data.slug}`,
    contentType: data.contentType,
    shortUrl: data.shortUrl,
    targetUrl: data.targetUrl,
    editToken,
    updatedAt: data.updatedAt,
  };
  upsertSavedQR(entry);
  await renderQRCanvas(entry.shortUrl, {
    slug: entry.slug,
    title: entry.title,
    isDynamic: true,
    caption: "QR dinámico vinculado en este navegador",
    link: entry.shortUrl,
    manageLink: buildManageLink(entry.slug, entry.editToken),
    downloadName: `qr-${entry.slug}.png`,
  });
  openEditPanel(entry);
}

toggleImportBtn.addEventListener("click", () => {
  const willShow = importForm.hidden;
  importForm.hidden = !willShow;
  importForm.classList.toggle("hidden", !willShow);
  importFeedback.textContent = "";
});

importForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  importFeedback.textContent = "Verificando clave...";
  const creds = parseManageCredentials(importInput.value);
  if (!creds) {
    importFeedback.textContent = "Formato no válido. Pega el link privado completo o usa slug:clave.";
    return;
  }
  try {
    await importByCredentials(creds.slug, creds.editToken);
    importInput.value = "";
    importForm.hidden = true;
    importForm.classList.add("hidden");
    importFeedback.textContent = "";
  } catch (error) {
    importFeedback.textContent = error.message;
  }
});

async function checkHashImportOnLoad() {
  if (!window.location.hash.startsWith("#edit=")) {
    return;
  }
  const creds = parseManageCredentials(window.location.hash);
  history.replaceState(null, "", window.location.pathname + window.location.search);
  if (!creds) return;
  try {
    await importByCredentials(creds.slug, creds.editToken);
  } catch (error) {
    statusMessage.textContent = error.message || "No se pudo abrir el link de edición.";
  }
}

syncDynamicVisibility();
renderSavedQRs();
checkHashImportOnLoad();
