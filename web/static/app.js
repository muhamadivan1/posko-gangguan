// Antarmuka Posko Gangguan (JavaScript biasa, tanpa framework).
// Fokus proyek ini adalah backend Go, jadi UI dibuat sesederhana mungkin:
// ambil data dari API, gambar ulang, dan dengarkan peristiwa SSE.
"use strict";

const API = "/api/v1";
const keadaan = { info: null, tiket: [], regu: [], dipilih: null, filter: "aktif=true" };
const $ = (sel) => document.querySelector(sel);

// ---------------------------------------------------------------- utilitas
// esc() wajib dipakai untuk semua teks dari pengguna agar tidak terjadi XSS.
function esc(s) {
  return String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
const jam = (iso) => (iso ? new Date(iso).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" }) : "-");
const label = (s) => String(s).replaceAll("_", " ").toLowerCase().replace(/^\w/, (c) => c.toUpperCase());

function toast(pesan, galat = false) {
  const el = $("#toast");
  el.textContent = pesan;
  el.className = "toast" + (galat ? " galat" : "");
  el.hidden = false;
  clearTimeout(toast.t);
  toast.t = setTimeout(() => (el.hidden = true), 3500);
}

// localStorage bisa melempar error (mode privat, kebijakan browser), jadi dibungkus try.
function simpanan(kunci, nilai) {
  try {
    if (nilai === undefined) return localStorage.getItem(kunci) || "";
    localStorage.setItem(kunci, nilai);
  } catch { return ""; }
}

async function api(path, opsi = {}) {
  const header = { "Content-Type": "application/json" };
  const kunci = simpanan("posko-kunci");
  if (kunci) header["X-API-Key"] = kunci;
  const res = await fetch(API + path, { ...opsi, headers: header });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error?.pesan || `HTTP ${res.status}`);
  return data;
}

// ---------------------------------------------------------------- peta
let peta = null;
const lapisan = { tiket: null, regu: null };

function siapkanPeta() {
  if (typeof L === "undefined") {
    $("#peta").innerHTML = '<div class="peta-gagal">Pustaka peta Leaflet gagal dimuat.<br>Fitur lain tetap berjalan.</div>';
    return;
  }
  peta = L.map("peta").setView([-6.912, 107.635], 13);
  L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19, attribution: "&copy; OpenStreetMap contributors",
  }).addTo(peta);
  lapisan.tiket = L.layerGroup().addTo(peta);
  lapisan.regu = L.layerGroup().addTo(peta);
  peta.on("click", (e) => {
    const f = $("#tab-baru");
    f.lat.value = e.latlng.lat.toFixed(6);
    f.lng.value = e.latlng.lng.toFixed(6);
    bukaTab("baru");
  });
}

const warnaPrioritas = { TINGGI: "#b91c1c", SEDANG: "#b45309", RENDAH: "#1d4ed8" };

let sudahDipaskan = false;

function gambarPeta() {
  if (!peta) return;
  // Saat pertama kali, atur zoom agar semua tiket dan regu terlihat.
  if (!sudahDipaskan && (keadaan.tiket.length || keadaan.regu.length)) {
    const titik = [...keadaan.tiket, ...keadaan.regu].map((x) => [x.lokasi.lat, x.lokasi.lng]);
    peta.fitBounds(titik, { padding: [30, 30] });
    sudahDipaskan = true;
  }
  lapisan.tiket.clearLayers();
  lapisan.regu.clearLayers();
  for (const t of keadaan.tiket) {
    const aktif = !["SELESAI", "DIBATALKAN"].includes(t.status);
    L.circleMarker([t.lokasi.lat, t.lokasi.lng], {
      radius: t.id === keadaan.dipilih ? 11 : 8,
      color: "#fff", weight: 2, fillOpacity: aktif ? 0.95 : 0.35,
      fillColor: aktif ? warnaPrioritas[t.prioritas] : "#6b7280",
    }).bindTooltip(`${esc(t.id)}<br>${esc(label(t.kategori))}`).on("click", () => pilih(t.id)).addTo(lapisan.tiket);
  }
  for (const r of keadaan.regu) {
    const ikon = L.divIcon({ className: "", html: `<div class="penanda-regu ${r.status}">${esc(r.id)}</div>`, iconSize: null });
    L.marker([r.lokasi.lat, r.lokasi.lng], { icon: ikon })
      .bindTooltip(`${esc(r.nama)} · ${esc(r.status)}`).addTo(lapisan.regu);
  }
}

// ---------------------------------------------------------------- render
function gambarKPI(r) {
  const kartu = [
    ["Tiket aktif", r.tiket_aktif, ""],
    ["Belum ada regu", r.tiket_per_status.BARU, r.tiket_per_status.BARU > 0 ? "kuning" : ""],
    ["SLA waspada", r.aktif_waspada, r.aktif_waspada > 0 ? "kuning" : ""],
    ["SLA terlampaui", r.aktif_terlampaui, r.aktif_terlampaui > 0 ? "merah" : ""],
    ["Regu siaga", `${r.regu_per_status.SIAGA} / ${Object.values(r.regu_per_status).reduce((a, b) => a + b, 0)}`, ""],
    ["Rata-rata tiba", r.jumlah_diukur_tiba ? `${r.rata_rata_tiba_menit} mnt` : "-", ""],
    ["Tiba tepat SLA", r.jumlah_diukur_tiba ? `${r.persen_tiba_tepat}%` : "-", ""],
    ["Pulih tepat SLA", r.jumlah_diukur_pulih ? `${r.persen_pulih_tepat}%` : "-", ""],
  ];
  $("#kpi").innerHTML = kartu
    .map(([l, a, c]) => `<div class="kartu ${c}"><div class="angka">${esc(a)}</div><div class="label">${esc(l)}</div></div>`)
    .join("");
}

function batangSLA(nama, h) {
  const lebar = Math.min(h.persen, 100);
  return `<div class="sla sla-${h.status}">
    <div class="baris kecil"><span>${nama}: ${esc(label(h.status))}</span><span>${h.berjalan_menit} / ${h.target_menit} mnt</span></div>
    <div class="batang"><span style="width:${lebar}%"></span></div></div>`;
}

function gambarDaftar() {
  const ul = $("#daftar-tiket");
  if (!keadaan.tiket.length) {
    ul.innerHTML = '<li class="kosong">Tidak ada tiket.</li>';
    return;
  }
  ul.innerHTML = keadaan.tiket.map((t) => {
    const aktif = !["SELESAI", "DIBATALKAN"].includes(t.status);
    const sla = aktif ? (t.tiba_pada ? batangSLA("Pulih", t.sla.pulih) : batangSLA("Tiba", t.sla.tiba)) : "";
    return `<li data-id="${esc(t.id)}" class="p-${t.prioritas} ${aktif ? "" : "tutup"} ${t.id === keadaan.dipilih ? "dipilih" : ""}">
      <div class="baris"><span class="id">${esc(t.id)}</span><span class="lencana s-${t.status}">${esc(label(t.status))}</span></div>
      <div class="alamat">${esc(t.alamat)}</div>
      <div class="baris kecil"><span>${esc(label(t.kategori))} · ${esc(t.prioritas)}</span><span>${t.nama_regu ? esc(t.nama_regu) : "tanpa regu"}</span></div>
      ${sla}</li>`;
  }).join("");
}

function gambarRegu() {
  $("#tabel-regu").innerHTML = keadaan.regu.map((r) => {
    let tombol = "";
    if (r.status === "SIAGA") tombol = `<button class="tombol sekunder kecil-t" data-regu="${esc(r.id)}" data-ke="ISTIRAHAT">Istirahatkan</button>`;
    if (r.status === "ISTIRAHAT") tombol = `<button class="tombol sekunder kecil-t" data-regu="${esc(r.id)}" data-ke="SIAGA">Siagakan</button>`;
    return `<tr><td><b>${esc(r.nama)}</b><div class="kecil">${esc(r.id)} · ${r.anggota.length} orang</div></td>
      <td>${esc(r.posko)}</td><td><span class="lencana r-${r.status}">${esc(label(r.status))}</span></td>
      <td class="id">${r.tiket_id ? `<a href="#" data-buka="${esc(r.tiket_id)}">${esc(r.tiket_id)}</a>` : "-"}</td><td>${tombol}</td></tr>`;
  }).join("");
}

// Teks tombol untuk setiap status tujuan.
const teksTombol = {
  PERJALANAN: ["Regu berangkat", ""], PENANGANAN: ["Regu tiba di lokasi", ""],
  SELESAI: ["Gangguan selesai", ""], BARU: ["Lepas regu", "sekunder"], DIBATALKAN: ["Batalkan tiket", "bahaya"],
};

async function gambarDetail() {
  const wadah = $("#tab-detail");
  const t = keadaan.tiket.find((x) => x.id === keadaan.dipilih) || (keadaan.dipilih && (await api("/tiket/" + keadaan.dipilih).catch(() => null)));
  if (!t) {
    wadah.innerHTML = '<p class="kosong">Pilih tiket dari antrean atau peta.</p>';
    return;
  }

  let blokRegu = "";
  if (t.status === "BARU") {
    const k = await api(`/tiket/${t.id}/kandidat?maks=4`).catch(() => ({ data: [] }));
    const daftar = k.data.length
      ? `<ul class="kandidat">${k.data.map((c, i) => `<li><span><b>${esc(c.regu.nama)}</b> <span class="kecil">${c.jarak_km} km · ±${c.perkiraan_tiba_menit} mnt</span></span>
          <button class="tombol ${i ? "sekunder" : ""} kecil-t" data-tugaskan="${esc(c.regu.id)}">Tugaskan</button></li>`).join("")}</ul>`
      : '<p class="kecil">Tidak ada regu siaga saat ini.</p>';
    blokRegu = `<div class="blok"><h3>Regu siaga terdekat</h3>${daftar}
      ${k.data.length ? '<button class="tombol" data-tugaskan="">Tugaskan regu terdekat</button>' : ""}</div>`;
  }

  const aksi = t.tujuan_berikutnya.filter((s) => s !== "DITUGASKAN" && teksTombol[s])
    .map((s) => `<button class="tombol ${teksTombol[s][1]}" data-status="${s}">${teksTombol[s][0]}</button>`).join("");

  wadah.innerHTML = `<div class="detail">
    <div class="baris"><span class="id">${esc(t.id)}</span><span class="lencana s-${t.status}">${esc(label(t.status))}</span></div>
    <h2 style="margin-top:6px;text-transform:none;color:inherit;font-size:16px">${esc(t.alamat)}</h2>
    <dl>
      <dt>Kategori</dt><dd>${esc(label(t.kategori))}</dd>
      <dt>Prioritas</dt><dd>${esc(t.prioritas)}</dd>
      <dt>Pelapor</dt><dd>${esc(t.pelapor)} ${t.id_pelanggan ? `<span class="kecil">(${esc(t.id_pelanggan)})</span>` : ""}</dd>
      <dt>Penyulang</dt><dd>${esc(t.penyulang || "-")}</dd>
      <dt>Keterangan</dt><dd>${esc(t.keterangan || "-")}</dd>
      <dt>Regu</dt><dd>${t.nama_regu ? `${esc(t.nama_regu)} <span class="kecil">(${t.jarak_km} km)</span>` : "-"}</dd>
      <dt>Dibuat</dt><dd>${jam(t.dibuat_pada)}</dd>
      <dt>Tiba / selesai</dt><dd>${jam(t.tiba_pada)} / ${jam(t.selesai_pada)}</dd>
    </dl>
    ${batangSLA("Tiba", t.sla.tiba)}${batangSLA("Pulih", t.sla.pulih)}
    ${blokRegu}
    ${aksi ? `<div class="blok"><h3>Ubah status</h3><input id="catatan" placeholder="Catatan (opsional)" maxlength="300" style="margin-bottom:6px"><div class="aksi">${aksi}</div></div>` : ""}
    <div class="blok"><h3>Riwayat</h3><ul class="riwayat">
      ${[...t.riwayat].reverse().map((k) => `<li class="${k.catatan.startsWith("PERINGATAN") ? "peringatan" : ""}"><b>${jam(k.waktu)}</b> ${k.ke ? esc(label(k.ke)) + " · " : ""}${esc(k.catatan)}</li>`).join("")}
    </ul></div></div>`;
}

// ---------------------------------------------------------------- data
async function muat() {
  try {
    const [tiket, regu, ringkas] = await Promise.all([api("/tiket?" + keadaan.filter), api("/regu"), api("/ringkasan")]);
    keadaan.tiket = tiket.data;
    keadaan.regu = regu.data;
    gambarKPI(ringkas);
    gambarDaftar();
    gambarRegu();
    gambarPeta();
    await gambarDetail();
  } catch (e) {
    toast("Gagal memuat data: " + e.message, true);
  }
}

// Banyak peristiwa bisa datang beruntun. Debounce: tunggu 150 ms tenang
// sebelum memuat ulang, supaya tidak memanggil API berkali-kali.
let tundaMuat;
const muatNanti = () => { clearTimeout(tundaMuat); tundaMuat = setTimeout(muat, 150); };

function dengarkanPeristiwa() {
  const es = new EventSource(API + "/peristiwa");
  const el = $("#koneksi");
  es.onopen = () => { el.className = "koneksi hidup"; el.textContent = "● langsung"; };
  es.onerror = () => { el.className = "koneksi mati"; el.textContent = "● menyambung ulang"; };
  for (const jenis of ["tiket.dibuat", "tiket.diperbarui", "regu.diperbarui", "data.direset"]) es.addEventListener(jenis, muatNanti);
  es.addEventListener("sla.terlampaui", (e) => {
    const p = JSON.parse(e.data);
    toast(`SLA terlampaui: ${p.data.id}`, true);
    muatNanti();
  });
}

function pilih(id) {
  keadaan.dipilih = id;
  bukaTab("detail");
  gambarDaftar();
  gambarPeta();
  gambarDetail();
}

function bukaTab(nama) {
  document.querySelectorAll(".tab button").forEach((b) => b.classList.toggle("aktif", b.dataset.tab === nama));
  $("#tab-detail").hidden = nama !== "detail";
  $("#tab-baru").hidden = nama !== "baru";
}

// ---------------------------------------------------------------- aksi
async function jalankan(aksi, pesanBerhasil) {
  try {
    await aksi();
    toast(pesanBerhasil);
    await muat();
  } catch (e) {
    toast(e.message, true);
  }
}

function pasangAcara() {
  $("#daftar-tiket").addEventListener("click", (e) => {
    const li = e.target.closest("li[data-id]");
    if (li) pilih(li.dataset.id);
  });
  $("#filter").addEventListener("change", (e) => { keadaan.filter = e.target.value; muat(); });
  document.querySelectorAll(".tab button").forEach((b) => b.addEventListener("click", () => bukaTab(b.dataset.tab)));

  $("#tab-detail").addEventListener("click", (e) => {
    const b = e.target.closest("button");
    if (!b) return;
    const id = keadaan.dipilih;
    if ("tugaskan" in b.dataset) {
      jalankan(() => api(`/tiket/${id}/tugaskan`, { method: "POST", body: JSON.stringify({ regu_id: b.dataset.tugaskan }) }), "Regu ditugaskan");
    } else if (b.dataset.status) {
      const catatan = $("#catatan")?.value || "";
      jalankan(() => api(`/tiket/${id}/status`, { method: "POST", body: JSON.stringify({ status: b.dataset.status, catatan }) }), "Status diperbarui");
    }
  });

  $("#tabel-regu").addEventListener("click", (e) => {
    const b = e.target.closest("button[data-regu]");
    const a = e.target.closest("a[data-buka]");
    if (a) { e.preventDefault(); keadaan.filter = ""; $("#filter").value = ""; muat().then(() => pilih(a.dataset.buka)); }
    if (b) jalankan(() => api(`/regu/${b.dataset.regu}/status`, { method: "POST", body: JSON.stringify({ status: b.dataset.ke }) }), "Status regu diperbarui");
  });

  $("#tab-baru").addEventListener("submit", async (e) => {
    e.preventDefault();
    const f = e.target;
    const data = Object.fromEntries(new FormData(f));
    data.lat = parseFloat(data.lat);
    data.lng = parseFloat(data.lng);
    const pesan = $("#pesan-form");
    try {
      const t = await api("/tiket", { method: "POST", body: JSON.stringify(data) });
      f.reset();
      pesan.className = "pesan";
      pesan.textContent = "Tersimpan sebagai " + t.id;
      await muat();
      pilih(t.id);
    } catch (err) {
      pesan.className = "pesan galat";
      pesan.textContent = err.message;
    }
  });

  $("#btn-reset").addEventListener("click", () => {
    keadaan.dipilih = null;
    jalankan(() => api("/demo/reset", { method: "POST" }), "Data demo dimuat ulang");
  });

  const kunci = $("#kunci");
  kunci.value = simpanan("posko-kunci");
  kunci.addEventListener("change", () => simpanan("posko-kunci", kunci.value));
}

// ---------------------------------------------------------------- mulai
(async function mulai() {
  try {
    keadaan.info = await api("/info");
  } catch (e) {
    toast("API tidak terjangkau: " + e.message, true);
    return;
  }
  const i = keadaan.info;
  $("#versi").textContent = "v" + i.versi;
  $("#wadah-kunci").hidden = !i.perlu_kunci;
  $("#btn-reset").hidden = !i.mode_demo;
  $("#pilih-kategori").innerHTML = i.kategori.map((k) => `<option value="${k.kode}">${label(k.kode)} (${k.prioritas_bawaan})</option>`).join("");
  $("#info-sla").textContent = "Target SLA demo (tiba/pulih): " + i.target_sla.map((s) => `${s.prioritas} ${s.tiba_menit}/${s.pulih_menit} mnt`).join(" · ");

  siapkanPeta();
  pasangAcara();
  await muat();
  dengarkanPeristiwa();
  // Batang SLA bergerak seiring waktu, jadi muat ulang berkala.
  setInterval(muat, 30000);
})();
