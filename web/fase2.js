const historyData = [];

const ctx = document.getElementById("runtimeChart").getContext("2d");
const runtimeChart = new Chart(ctx, {
  type: "line",
  data: {
    labels: [],
    datasets: [
      {
        label: "Iteratif (ns)",
        data: [],
        borderColor: "#16a34a",
        backgroundColor: "#4dff5a",
        pointBackgroundColor: "#4dff5a",
        pointBorderColor: "#082411",
        pointRadius: 5,
        borderWidth: 2.5,
        tension: 0.2,
      },
      {
        label: "Rekursif (ns)",
        data: [],
        borderColor: "#0f2417",
        backgroundColor: "#0f2417",
        pointBackgroundColor: "#fffcfc",
        pointBorderColor: "#0f2417",
        pointStyle: "rectRot",
        pointRadius: 5,
        borderWidth: 2.5,
        borderDash: [5, 4],
        tension: 0.2,
      },
    ],
  },
  options: {
    responsive: true,
    maintainAspectRatio: false,
    interaction: {
      mode: "index",
      intersect: false,
    },
    plugins: {
      legend: {
        labels: {
          color: "#0f2417",
          font: { weight: "600" },
        },
      },
    },
    scales: {
      x: {
        title: {
          display: true,
          text: "Ukuran Masukan (n tim)",
          color: "#0f2417",
          font: { weight: "600" },
        },
        grid: { color: "#e8f2ea" },
      },
      y: {
        title: {
          display: true,
          text: "Running Time (nanodetik)",
          color: "#0f2417",
          font: { weight: "600" },
        },
        beginAtZero: true,
        grid: { color: "#e8f2ea" },
      },
    },
  },
});

function setStatus(text) {
  document.getElementById("statusBadge").textContent = text;
}

function setButtonsDisabled(disabled) {
  document.getElementById("btnRun").disabled = disabled;
  document.getElementById("btnBatch").disabled = disabled;
  document.getElementById("btnReset").disabled = disabled;
}

async function fetchCalculation(n, method, runs) {
  const errorBox = document.getElementById("errorMsg");
  errorBox.style.display = "none";

  try {
    const res = await fetch(`/api/calculate?n=${n}&method=${method}&runs=${runs}`);
    const data = await res.json();
    if (!res.ok) {
      errorBox.textContent = data.error || "Terjadi kesalahan validasi input.";
      errorBox.style.display = "block";
      return null;
    }
    return data;
  } catch (err) {
    errorBox.textContent = "Gagal terhubung ke server Go. Pastikan 'go run main.go' sedang berjalan.";
    errorBox.style.display = "block";
    return null;
  }
}

function updateUI(data) {
  // 1. Tampilkan Ringkasan & Sampel Klub FIFA
  document.getElementById("teamInfo").style.display = "block";
  document.getElementById("teamCount").textContent = data.n.toLocaleString("id-ID");
  document.getElementById("factLabel").textContent = `${data.n}!`;
  document.getElementById("factPreview").textContent = data.result_preview;
  document.getElementById("digitCount").textContent = data.digit_count.toLocaleString("id-ID");

  const badges = document.getElementById("teamBadges");
  badges.innerHTML = data.teams_sample
    .map((team) => `<span class="badge">${team}</span>`)
    .join("");

  if (data.n > data.teams_sample.length) {
    const remaining = data.n - data.teams_sample.length;
    badges.innerHTML += `<span class="badge badge-more">+${remaining.toLocaleString("id-ID")} entitas lainnya</span>`;
  }

  // 2. Simpan / Perbarui Data Riwayat (Hindari duplikasi pada n yang sama)
  const ops = data.iterative.executed
    ? data.iterative.basic_operations
    : data.recursive.basic_operations;
  const iterTime = data.iterative.executed ? data.iterative.time_ns : null;
  const recTime = data.recursive.executed ? data.recursive.time_ns : null;

  const entry = {
    n: data.n,
    ops: ops,
    iterTime: iterTime,
    recTime: recTime,
    digits: data.digit_count,
  };

  const existingIdx = historyData.findIndex((item) => item.n === data.n);
  if (existingIdx !== -1) {
    historyData[existingIdx] = entry;
  } else {
    historyData.push(entry);
  }
  historyData.sort((a, b) => a.n - b.n);

  // 3. Render Tabel Perbandingan
  const tbody = document.getElementById("resultTableBody");
  tbody.innerHTML = historyData
    .map((row) => {
      let ratioText = "-";
      if (row.iterTime !== null && row.recTime !== null && row.iterTime > 0) {
        ratioText = `<span class="ratio-pill">${(row.recTime / row.iterTime).toFixed(2)}x</span>`;
      }

      return `
        <tr>
          <td><strong>${row.n.toLocaleString("id-ID")}</strong></td>
          <td>${row.ops.toLocaleString("id-ID")}</td>
          <td>${row.iterTime !== null ? row.iterTime.toLocaleString("id-ID") : "-"}</td>
          <td>${row.recTime !== null ? row.recTime.toLocaleString("id-ID") : "-"}</td>
          <td>${ratioText}</td>
          <td>${row.digits.toLocaleString("id-ID")}</td>
        </tr>
      `;
    })
    .join("");

  // 4. Perbarui Grafik Chart.js
  runtimeChart.data.labels = historyData.map((r) => r.n);
  runtimeChart.data.datasets[0].data = historyData.map((r) => r.iterTime);
  runtimeChart.data.datasets[1].data = historyData.map((r) => r.recTime);
  runtimeChart.update();
}

async function runSingle() {
  const n = document.getElementById("inputN").value;
  const method = document.getElementById("method").value;
  const runs = document.getElementById("runs").value;

  setButtonsDisabled(true);
  setStatus(`Menghitung n = ${n}...`);

  const data = await fetchCalculation(n, method, runs);
  if (data) {
    updateUI(data);
    setStatus(`Selesai (n = ${data.n})`);
  } else {
    setStatus("Input Tidak Valid");
  }

  setButtonsDisabled(false);
}

async function runBatch() {
  resetData();
  const runs = document.getElementById("runs").value;
  // 12 titik ukuran masukan mencakup skala kecil, menengah, batas klub FIFA (926), dan stress test
  const testSizes = [1, 5, 10, 20, 50, 100, 250, 500, 926, 2000, 5000, 10000];

  setButtonsDisabled(true);
  for (let i = 0; i < testSizes.length; i++) {
    const n = testSizes[i];
    setStatus(`Menguji n = ${n} (${i + 1}/${testSizes.length})...`);
    const data = await fetchCalculation(n, "both", runs);
    if (data) {
      updateUI(data);
    }
  }
  setStatus("Uji Otomatis Selesai (12 Titik)");
  setButtonsDisabled(false);
}

function resetData() {
  historyData.length = 0;
  document.getElementById("teamInfo").style.display = "none";
  document.getElementById("errorMsg").style.display = "none";
  document.getElementById("resultTableBody").innerHTML = `
    <tr class="empty-row">
      <td colspan="6">Belum ada data pengujian. Klik <strong>Hitung & Uji</strong> atau <strong>Uji Otomatis</strong> untuk memulai.</td>
    </tr>
  `;
  runtimeChart.data.labels = [];
  runtimeChart.data.datasets[0].data = [];
  runtimeChart.data.datasets[1].data = [];
  runtimeChart.update();
  setStatus("Siap Diuji");
}

function exportCSV() {
  if (historyData.length === 0) {
    alert("Belum ada data hasil pengujian untuk diunduh.");
    return;
  }

  const headers = ["Input_Size_n", "Operasi_Dasar", "Iteratif_ns", "Rekursif_ns", "Jumlah_Digit"];
  const rows = historyData.map((r) => [
    r.n,
    r.ops,
    r.iterTime ?? "",
    r.recTime ?? "",
    r.digits,
  ]);

  const csvContent =
    "data:text/csv;charset=utf-8," +
    [headers.join(","), ...rows.map((e) => e.join(","))].join("\n");

  const encodedUri = encodeURI(csvContent);
  const link = document.createElement("a");
  link.setAttribute("href", encodedUri);
  link.setAttribute("download", "hasil_benchmark_faktorial_fifa.csv");
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}