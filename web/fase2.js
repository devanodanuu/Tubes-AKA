// Fase 2: data dummy sama grafik

var tabel = document.getElementById("hasil");
var boxGrafik = document.querySelector(".box-grafik");
var grafik;

// biar halaman ga reload kalau tekan enter
document.querySelector("form").onsubmit = function () {
  return false;
};

document.getElementById("btnHitung").onclick = function () {
  var metode = document.getElementById("pilihMetode").value;
  // input dipisah berdasarkan koma
  var daftar = document.getElementById("daftarN").value.split(",");

  var label = [];
  var dataIter = [];
  var dataRek = [];
  var isiTabel = "";

  for (var i = 0; i < daftar.length; i++) {
    var n = Number(daftar[i]);

    // cek input
    if (n < 1 || n > 10000 || !Number.isInteger(n)) {
      alert("Input harus angka bulat 1 - 10000");
      return;
    }

    // data dummy dulu, nanti diganti data dari Go
    var iter = n * 50;
    var rek = n * 70;

    // kosongkan metode yang tidak dipilih
    if (metode == "iterative") {
      rek = "-";
    }
    if (metode == "recursive") {
      iter = "-";
    }

    label.push(n);
    // grafik pakai null kalau metodenya tidak dipilih
    if (iter == "-") {
      dataIter.push(null);
    } else {
      dataIter.push(iter);
    }
    if (rek == "-") {
      dataRek.push(null);
    } else {
      dataRek.push(rek);
    }

    isiTabel += "<tr>";
    isiTabel += "<td>" + n + "</td>";
    isiTabel += "<td>" + iter + "</td>";
    isiTabel += "<td>" + rek + "</td>";
    isiTabel += "<td>-</td>";
    isiTabel += "<td>-</td>";
    isiTabel += "</tr>";
  }

  tabel.innerHTML = isiTabel;

  // hapus grafik lama biar ga numpuk
  if (grafik) {
    grafik.destroy();
  }
  boxGrafik.style.lineHeight = "normal";
  boxGrafik.innerHTML = "<canvas id='canvasGrafik'></canvas>";

  grafik = new Chart(document.getElementById("canvasGrafik"), {
    type: "line",
    data: {
      labels: label,
      datasets: [
        { label: "Iteratif (dummy)", data: dataIter, borderColor: "blue" },
        { label: "Rekursif (dummy)", data: dataRek, borderColor: "red" }
      ]
    },
    options: { maintainAspectRatio: false }
  });
};

// tombol reset
document.getElementById("btnReset").onclick = function () {
  if (grafik) {
    grafik.destroy();
  }
  tabel.innerHTML = "<tr><td colspan='5'>Belum ada data</td></tr>";
  boxGrafik.style.lineHeight = "";
  boxGrafik.innerHTML = "Area grafik";
};
