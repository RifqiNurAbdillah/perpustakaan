document.addEventListener("DOMContentLoaded", () => {
    const searchInput = document.getElementById("search-input");
    const searchBtn = document.getElementById("search-button");
    const bookListContainer = document.getElementById("book-list-container");

    // Modal Elements
    const reportModal = document.getElementById("report-modal");
    const btnOpenReport = document.getElementById("btn-open-report");
    const btnCloseReport = document.getElementById("btn-close-report");
    const btnCloseReport2 = document.getElementById("btn-close-report-2"); // Tombol Batal
    const btnPrintProcess = document.getElementById("btn-print-process");
    const reportMonth = document.getElementById("report-month");
    const reportYear = document.getElementById("report-year");

    // Set default year
    if(reportYear) reportYear.value = new Date().getFullYear();
    if(reportMonth) reportMonth.value = new Date().getMonth();

    let adminStatusFilter = "";
    let allTransactionsData = []; 

    // ==========================================
    // 1. LOAD DATA PINJAMAN (TAMPILAN PERSIS MEMBER)
    // ==========================================
    async function loadDaftarPinjam(searchQuery = '') {
        bookListContainer.innerHTML = `<p class="text-center text-gray-500 mt-10"><i class="fas fa-spinner fa-spin"></i> Memuat daftar...</p>`;

        try {
            const res = await fetch("http://139.59.97.110:3030/api/admin/daftar-pinjam/", {
                credentials: "include"
            });
            if (!res.ok) throw new Error("Gagal memuat data");

            const data = await res.json();
            allTransactionsData = data; 
            bookListContainer.innerHTML = '';

            if (!data || data.length === 0) {
                bookListContainer.innerHTML = `
                <div class="flex flex-col items-center justify-center py-10 text-gray-400">
                    <i class="fas fa-inbox text-4xl mb-2"></i>
                    <p>Belum ada pengajuan peminjaman.</p>
                </div>`;
                return;
            }

            const filtered = data.filter(item =>
                item.id.toString().includes(searchQuery) || 
                (item.userName && item.userName.toLowerCase().includes(searchQuery.toLowerCase())) ||
                (item.bookTitle && item.bookTitle.toLowerCase().includes(searchQuery.toLowerCase()))
            );

            if (filtered.length === 0) {
                bookListContainer.innerHTML = `<p class="text-center text-gray-500 py-4">Tidak ada data ditemukan.</p>`;
                return;
            }

            filtered.forEach(item => {
                // Layout Card: Sama persis dengan Member (Responsive Flex)
                const card = document.createElement("div");
                card.className = "bg-white p-4 rounded-xl shadow-sm border border-gray-200 hover:shadow-md transition flex flex-col md:flex-row gap-4 relative";
                
                // Normalisasi Status untuk filter
                const currentStatus = item.status ? item.status.toUpperCase() : "";
                card.setAttribute("data-status", currentStatus);

                // --- 1. WRAPPER KIRI (GAMBAR + INFO) ---
                const contentWrapper = document.createElement('div');
                contentWrapper.className = 'flex flex-row gap-4 flex-1 min-w-0';

                // --- A. GAMBAR BUKU (STYLE BLUR - PERSIS MEMBER) ---
                const imgWrapper = document.createElement('div');
                imgWrapper.className = 'relative w-20 h-28 md:w-24 md:h-36 flex-shrink-0 overflow-hidden rounded-lg bg-gray-900 shadow-sm border border-gray-200 group cursor-pointer';
                
                let coverSrc = item.coverFile ? '/' + item.coverFile : '/uploads/default_book.png';
                imgWrapper.innerHTML = `
                    <div class="absolute inset-0 bg-cover bg-center blur-sm opacity-50 scale-125 transition duration-500 group-hover:scale-150" 
                        style="background-image: url('${coverSrc}');">
                    </div>
                    <div class="relative z-10 h-full w-full flex items-center justify-center p-1">
                        <img src="${coverSrc}" alt="${item.bookTitle}" 
                            class="h-full w-auto max-w-full object-contain shadow-md transform group-hover:scale-105 transition duration-500 rounded-sm">
                    </div>
                `;
                contentWrapper.appendChild(imgWrapper);

                // --- B. INFO TEXT ---
                const info = document.createElement('div');
                info.className = "flex flex-col gap-1 flex-1 min-w-0";

                // 1. Header (ID + User + Badge)
                let headerHtml = `
                    <div class="flex items-center gap-2 mb-2 flex-wrap">
                        <div class="flex items-center bg-gray-100 text-gray-700 text-xs md:text-sm font-bold px-3 py-1.5 rounded-lg border border-gray-300 shadow-sm">
                            <span class="mr-2">ID: #${item.id}</span>
                            <button onclick="copyToClipboard('${item.id}')" 
                                    class="w-6 h-6 flex items-center justify-center bg-white border border-gray-300 rounded hover:bg-indigo-50 hover:text-indigo-600 transition" 
                                    title="Salin ID">
                                <i class="far fa-copy text-xs"></i>
                            </button>
                        </div>
                        ${getStatusBadge(currentStatus)}
                    </div>

                    <div class="flex items-center gap-2 text-xs text-gray-500 mb-1">
                        <i class="fas fa-user-circle text-indigo-500"></i>
                        <span class="font-semibold text-gray-700">@${item.userName}</span>
                    </div>

                    <h3 class="text-base md:text-xl font-bold text-gray-800 leading-tight line-clamp-2" title="${item.bookTitle}">
                        ${item.bookTitle}
                    </h3>

                `;
                if (item.bookCode && (currentStatus === 'DIPINJAM' || currentStatus === 'HILANG')) {
                    headerHtml += `<div class="text-sm text-gray-500 mt-1">Kode Buku: ${item.bookCode}</div>`;
                }

if (item.bookCodeHistory && item.bookCodeHistory.length && currentStatus === 'DIKEMBALIKAN') {
    headerHtml += `<div class="text-sm text-gray-500 mt-1">Kode Buku: ${item.bookCodeHistory.join(", ")}</div>`;
}

                // 2. Helper Date
                const fmtDate = (dateStr) => {
                    if (!dateStr) return "-";
                    return new Date(dateStr).toLocaleDateString('id-ID', { 
                        day: 'numeric', month: 'short', year: 'numeric',
                        hour: '2-digit', minute: '2-digit'
                    });
                };

                // 3. Timeline
                let timelineHtml = `<div class="mt-2 text-xs text-gray-600 space-y-1">`;
                
                if (currentStatus === 'DIAJUKAN') {
                    timelineHtml += `<p><i class="far fa-clock w-4 text-center"></i> Diajukan: <span class="font-medium text-gray-900">${fmtDate(item.dateRequested)}</span></p>`;
                } else if (currentStatus === 'DISETUJUI') {
                     timelineHtml += `<p class="text-blue-600"><i class="fas fa-check w-4 text-center"></i> Disetujui: <b>${fmtDate(item.dateApproved)}</b></p>`;
                     timelineHtml += `<p class="text-gray-400 italic text-[10px] mt-1">Menunggu diambil member...</p>`;
                } else if (currentStatus === 'DIPINJAM') {
                    timelineHtml += `<p class="text-indigo-600"><i class="fas fa-hand-holding w-4 text-center"></i> Dipinjam: <b>${fmtDate(item.dateBorrowed)}</b></p>`;
                    timelineHtml += `<p class="text-gray-500"><i class="fas fa-flag-checkered w-4 text-center"></i> Batas: <b>${fmtDate(item.dateDue)}</b></p>`;
                    
                    // Cek Telat
                    if (item.dateDue) {
                        const dueDate = new Date(item.dateDue);
                        const now = new Date();
                        if (now > dueDate) {
                            const diffDays = Math.ceil((now - dueDate) / (1000 * 60 * 60 * 24));
                            timelineHtml += `<span class="text-red-600 font-bold ml-5 text-[10px] bg-red-50 px-2 py-0.5 rounded border border-red-100">Telat ${diffDays} hari</span>`;
                        }
                    }
                } else if (currentStatus === 'DIKEMBALIKAN') {
                    timelineHtml += `<p class="text-green-600"><i class="fas fa-undo w-4 text-center"></i> Kembali: <b>${fmtDate(item.dateReturned)}</b></p>`;
                } else {
                    // Status Reject/Cancel/Lost
                    const dateEnd = item.dateRejected || item.dateCanceled || item.dateLost;
                    timelineHtml += `<p>Selesai: <b>${fmtDate(dateEnd)}</b></p>`;
                }

                // Info Denda
                if (item.fineTotal > 0) {
                    timelineHtml += `
                        <div class="mt-2 inline-flex items-center gap-1 bg-red-50 text-red-700 px-2 py-1 rounded border border-red-200 text-xs font-bold w-fit shadow-sm">
                            <i class="fas fa-money-bill-wave"></i> 
                            Denda: Rp ${Number(item.fineTotal).toLocaleString("id-ID")}
                        </div>`;
                }
                timelineHtml += `</div>`;

                info.innerHTML = headerHtml + timelineHtml;
                contentWrapper.appendChild(info);
                card.appendChild(contentWrapper);

                // --- 2. WRAPPER KANAN (TOMBOL AKSI) ---
                // Menggunakan layout flex-col di desktop agar tombol tersusun rapi ke bawah
                const actionsDiv = document.createElement("div");
                actionsDiv.className = "flex flex-row md:flex-col gap-2 w-full md:w-auto md:min-w-[150px] justify-end md:justify-center mt-2 md:mt-0 border-t md:border-t-0 md:border-l border-gray-100 pt-2 md:pt-0 md:pl-4";

                // Fungsi Buat Tombol
                const createBtn = (label, colorClass, newStatus, iconClass) => {
                    const btn = document.createElement("button");
                    btn.className = `flex-1 md:flex-none w-full px-3 py-2 rounded text-xs font-bold transition flex items-center justify-center gap-2 shadow hover:shadow-md active:scale-95 ${colorClass}`;
                    btn.innerHTML = `<i class="${iconClass}"></i> ${label}`;
                    btn.onclick = () => updateStatus(item, newStatus);
                    return btn;
                };

                // Logic Tombol Admin
                if (currentStatus === 'DIAJUKAN') {
                    actionsDiv.appendChild(createBtn("Setujui", "bg-blue-600 text-white hover:bg-blue-700", "DISETUJUI", "fas fa-check"));
                    actionsDiv.appendChild(createBtn("Tolak", "bg-red-500 text-white hover:bg-red-600", "DITOLAK", "fas fa-times"));
                } else if (currentStatus === 'DISETUJUI') {
                    actionsDiv.appendChild(createBtn("Serahkan", "bg-indigo-600 text-white hover:bg-indigo-700", "DIPINJAM", "fas fa-hand-holding"));
                    actionsDiv.appendChild(createBtn("Batalkan", "bg-orange-500 text-white hover:bg-orange-600", "DIBATALKAN", "fas fa-ban"));
                } else if (currentStatus === 'DIPINJAM') {
                    actionsDiv.appendChild(createBtn("Terima", "bg-green-600 text-white hover:bg-green-700", "DIKEMBALIKAN", "fas fa-undo"));
                    actionsDiv.appendChild(createBtn("Hilang", "bg-gray-800 text-white hover:bg-gray-900", "HILANG", "fas fa-skull"));
                } else {
                    const statusText = document.createElement("div");
                    statusText.className = "text-center text-xs text-gray-400 italic py-2";
                    statusText.innerHTML = "Selesai";
                    actionsDiv.appendChild(statusText);
                }

                card.appendChild(actionsDiv);
                bookListContainer.appendChild(card);
            });
            
            if(adminStatusFilter) applyAdminStatusFilter();

        } catch (err) {
            console.error(err);
            bookListContainer.innerHTML = `<p class="text-center text-red-500">Gagal memuat daftar.</p>`;
        }
    }

    // --- Helper Badge Status ---
    function getStatusBadge(status) {
        let colorClass = "bg-gray-100 text-gray-600 border-gray-200";
        if (status === 'DIAJUKAN') colorClass = "bg-yellow-100 text-yellow-800 border-yellow-300";
        else if (status === 'DISETUJUI') colorClass = "bg-blue-100 text-blue-800 border-blue-300";
        else if (status === 'DIPINJAM') colorClass = "bg-indigo-100 text-indigo-800 border-indigo-300";
        else if (status === 'DIKEMBALIKAN') colorClass = "bg-green-100 text-green-800 border-green-300";
        else if (status === 'DITOLAK') colorClass = "bg-red-100 text-red-800 border-red-300";
        else if (status === 'DIBATALKAN') colorClass = "bg-orange-100 text-orange-800 border-orange-300";
        else if (status === 'HILANG') colorClass = "bg-gray-800 text-white border-black";

        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wide border ${colorClass} shadow-sm">${status}</span>`;
    }

    // ==========================================
    // 2. FUNGSI UPDATE STATUS (Admin Logic)
    // ==========================================
    async function updateStatus(item, newStatus) {
        const id = item.id;
        const currentFine = item.fineTotal || 0;
        const bookPrice = item.bookPrice || 0;

        let confirmMsg = `Ubah status menjadi ${newStatus}?`;

        if (newStatus === 'DIPINJAM') {
            let bookCode = prompt(`Serahkan buku "${item.bookTitle}" ke @${item.userName}.\nMasukkan kode buku:`);
            if (!bookCode || bookCode.trim() === "") {
                alert("Kode buku wajib diisi!");
                return;
            }
            bookCode = bookCode.trim();

            // --- Update book_code_history ---
            let bookCodeHistory = item.bookCodeHistory || []; // Ambil riwayat lama
            if (!Array.isArray(bookCodeHistory)) bookCodeHistory = []; // fallback
            bookCodeHistory.push(bookCode); // tambahkan kode baru

            // Sertakan kode buku & history ke body PATCH
            try {
                const res = await fetch(`http://139.59.97.110:3030/api/admin/daftar-pinjam/${item.id}`, {
                    method: "PATCH",
                    credentials: "include",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ 
                        status: newStatus, 
                        bookCode: bookCode,
                        bookCodeHistory: bookCodeHistory
                    })
                });

                if (!res.ok) throw new Error(await res.text());
                
                alert("Buku berhasil diserahkan dan kode buku tersimpan!");
                loadDaftarPinjam(searchInput.value.trim());

            } catch (err) {
                alert("Gagal update status: " + err.message);
            }

            return;
        }

        else if (newStatus === 'DIKEMBALIKAN') {
            confirmMsg = "Buku sudah diterima kembali fisik?";
            if (currentFine > 0) {
                confirmMsg += `\n\n⚠️ MEMBER MEMILIKI DENDA: Rp ${currentFine.toLocaleString("id-ID")}. Pastikan sudah dibayar.`;
            }
        }
        else if (newStatus === 'HILANG') {
            const totalBayar = currentFine + bookPrice;
            confirmMsg = `Konfirmasi Buku HILANG?\n` +
                         `----------------------------------\n` +
                         `Denda Telat : Rp ${currentFine.toLocaleString("id-ID")}\n` +
                         `Harga Buku  : Rp ${bookPrice.toLocaleString("id-ID")}\n` +
                         `----------------------------------\n` +
                         `TOTAL BAYAR : Rp ${totalBayar.toLocaleString("id-ID")}\n\n` +
                         `Lanjutkan status menjadi HILANG?`;
        }

        if (!confirm(confirmMsg)) return;

        try {
            const res = await fetch(`http://139.59.97.110:3030/api/admin/daftar-pinjam/${id}`, {
                method: "PATCH",
                credentials: "include",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ status: newStatus })
            });
            
            if (!res.ok) throw new Error(await res.text());
            
            alert("Status berhasil diperbarui!");
            loadDaftarPinjam(searchInput.value.trim());

        } catch (err) {
            alert("Gagal update status: " + err.message);
        }
    }

    // ==========================================
    // 3. FILTER & SEARCH LOGIC
    // ==========================================
    
    // Logic Filter Tombol Pil (Horizontal)
    const filterButtons = document.querySelectorAll("#admin-filter-options button");
    
    filterButtons.forEach(btn => {
        btn.addEventListener("click", () => {
            // Reset Styles
            filterButtons.forEach(b => {
                b.className = "filter-btn flex-none px-5 py-2 text-sm font-medium bg-gray-200 text-gray-700 border border-transparent rounded-full hover:bg-gray-300 transition shadow-sm cursor-pointer";
            });

            // Set Active Style
            const status = btn.dataset.status;
            let activeClass = "ring-2 ring-indigo-500 bg-indigo-100 text-indigo-700"; 
            
            if (status === 'DIAJUKAN') activeClass = "bg-yellow-100 text-yellow-800 border-yellow-400 ring-1 ring-yellow-400";
            else if (status === 'DISETUJUI') activeClass = "bg-blue-100 text-blue-800 border-blue-400 ring-1 ring-blue-400";
            else if (status === 'DIPINJAM') activeClass = "bg-indigo-100 text-indigo-800 border-indigo-400 ring-1 ring-indigo-400";
            else if (status === 'DIKEMBALIKAN') activeClass = "bg-green-100 text-green-800 border-green-400 ring-1 ring-green-400";
            else if (status === 'DITOLAK') activeClass = "bg-red-100 text-red-800 border-red-400 ring-1 ring-red-400";
            else if (status === 'DIBATALKAN') activeClass = "bg-orange-100 text-orange-800 border-orange-400 ring-1 ring-orange-400";
            else if (status === 'HILANG') activeClass = "bg-black text-white ring-1 ring-gray-600";

            btn.className = `filter-btn flex-none px-5 py-2 text-sm font-medium rounded-full transition shadow-md ${activeClass}`;

            adminStatusFilter = status || "";
            
            // Efek Loading Halus
            bookListContainer.classList.add("opacity-50");
            setTimeout(() => {
                applyAdminStatusFilter();
                bookListContainer.classList.remove("opacity-50");
            }, 150);
        });
    });

    function applyAdminStatusFilter() {
        const cards = bookListContainer.querySelectorAll("div[data-status]");
        cards.forEach(card => {
            const status = card.getAttribute("data-status");
            if (adminStatusFilter === "" || status === adminStatusFilter) {
                card.classList.remove("hidden");
                card.classList.add("flex");
            } else {
                card.classList.add("hidden");
                card.classList.remove("flex");
            }
        });
    }

    searchBtn.addEventListener("click", () => loadDaftarPinjam(searchInput.value.trim()));
    searchInput.addEventListener("keyup", e => { if (e.key === "Enter") loadDaftarPinjam(searchInput.value.trim()); });

    // ==========================================
    // 4. LOGIKA CETAK LAPORAN (PDF) - PERBAIKAN
    // ==========================================
    const toggleModal = (show) => {
        if(show) {
            reportModal.classList.remove("hidden");
            setTimeout(() => {
                reportModal.firstElementChild.classList.remove("scale-95");
                reportModal.firstElementChild.classList.add("scale-100");
            }, 10);
        } else {
            reportModal.firstElementChild.classList.remove("scale-100");
            reportModal.firstElementChild.classList.add("scale-95");
            setTimeout(() => reportModal.classList.add("hidden"), 150);
        }
    };

    if(btnOpenReport) btnOpenReport.addEventListener("click", () => toggleModal(true));
    if(btnCloseReport) btnCloseReport.addEventListener("click", () => toggleModal(false));
    if(btnCloseReport2) btnCloseReport2.addEventListener("click", () => toggleModal(false));

    window.addEventListener("click", (e) => {
        if (e.target === reportModal) toggleModal(false);
    });

    if(btnPrintProcess) {
        btnPrintProcess.addEventListener("click", () => {
            const monthIndex = parseInt(reportMonth.value);
            const year = parseInt(reportYear.value);
            const monthNames = ["Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"];
            
            generateMonthlyPDF(monthIndex, year, monthNames[monthIndex]);
            toggleModal(false);
        });
    }

        function generateMonthlyPDF(monthIndex, year, monthName) {
        const { jsPDF } = window.jspdf;
        const doc = new jsPDF();
        const formatRupiah = (num) => "Rp " + Number(num).toLocaleString("id-ID");

        // --- HEADER ---
        doc.setFontSize(16); doc.setFont("helvetica", "bold");
        doc.text(`Laporan Sirkulasi - ${monthName} ${year}`, 14, 20);
        doc.setFontSize(10); doc.setFont("helvetica", "normal");
        doc.text("Libra | Library Area System", 14, 26);
        doc.text(`Dicetak: ${new Date().toLocaleDateString('id-ID')}`, 14, 31);
        doc.setLineWidth(0.5); doc.line(14, 35, 196, 35);

        let finalY = 40;
        let totalDendaBulanIni = 0;

        // --- DATA BUCKETS ---
        const rowsDipinjam = [];
        const rowsDikembalikan = [];
        const rowsHilang = [];

        allTransactionsData.forEach(trx => {
            // PEMINJAMAN
            const dateRef = trx.dateBorrowed || trx.dateApproved;
            if (dateRef) {
                const d = new Date(dateRef);
                if (d.getMonth() === monthIndex && d.getFullYear() === year) {
                    rowsDipinjam.push([
                        rowsDipinjam.length + 1,
                        d.toLocaleDateString('id-ID'),
                        trx.bookCodeHistory || "-",
                        `${trx.userName} meminjam buku "${trx.bookTitle}"`
                    ]);
                }
            }

            // PENGEMBALIAN
            if (trx.status === 'DIKEMBALIKAN' && trx.dateReturned) {
                const d = new Date(trx.dateReturned);
                if (d.getMonth() === monthIndex && d.getFullYear() === year) {
                    let ket = `${trx.userName} mengembalikan buku "${trx.bookTitle}"`;
                    let denda = "-";
                    if (trx.fineTotal > 0) {
                        ket += " (Terlambat)";
                        denda = formatRupiah(trx.fineTotal);
                        totalDendaBulanIni += trx.fineTotal;
                    }
                    rowsDikembalikan.push([
                        rowsDikembalikan.length + 1,
                        d.toLocaleDateString('id-ID'),
                        trx.bookCodeHistory || "-",
                        ket,
                        denda
                    ]);
                }
            }

            // BUKU HILANG
            if (trx.status === 'HILANG') {
                const dateLost = trx.dateLost || trx.dateReturned;
                if (dateLost) {
                    const d = new Date(dateLost);
                    if (d.getMonth() === monthIndex && d.getFullYear() === year) {
                        let ket = `${trx.userName} menghilangkan buku "${trx.bookTitle}"`;
                        totalDendaBulanIni += trx.fineTotal;
                        rowsHilang.push([
                            rowsHilang.length + 1,
                            d.toLocaleDateString('id-ID'),
                            trx.bookCodeHistory || "-",
                            ket,
                            formatRupiah(trx.fineTotal)
                        ]);
                    }
                }
            }
        });

        // --- TABEL PEMINJAMAN ---
        doc.setFontSize(12); doc.setFont("helvetica", "bold"); doc.setTextColor(0);
        doc.text("A. Daftar Peminjaman Buku", 14, finalY);
        finalY += 5;

        if (rowsDipinjam.length > 0) {
            doc.autoTable({
                startY: finalY,
                head: [['No', 'Tanggal', 'Kode Buku', 'Keterangan']],
                body: rowsDipinjam,
                theme: 'grid',
                margin: { left: 14, right: 14 },
                headStyles: { fillColor: [63, 81, 181] },
                columnStyles: {
                    0: { cellWidth: 10, halign: 'center' },
                    1: { cellWidth: 30 },
                    2: { cellWidth: 40 },
                    3: { cellWidth: 'auto', cellPadding: 2 }
                },
                styles: { overflow: 'linebreak', fontSize: 10 }
            });
            finalY = doc.lastAutoTable.finalY + 10;
        } else {
            doc.setFontSize(10); doc.setFont("helvetica", "italic"); doc.setTextColor(100);
            doc.text("(Tidak ada transaksi peminjaman bulan ini)", 14, finalY + 5);
            finalY += 15;
        }

        // --- TABEL PENGEMBALIAN ---
        doc.setFontSize(12); doc.setFont("helvetica", "bold"); doc.setTextColor(0);
        doc.text("B. Daftar Pengembalian Buku", 14, finalY);
        finalY += 5;

        if (rowsDikembalikan.length > 0) {
            doc.autoTable({
                startY: finalY,
                head: [['No', 'Tanggal', 'Kode Buku', 'Keterangan', 'Denda']],
                body: rowsDikembalikan,
                theme: 'grid',
                margin: { left: 14, right: 14 },
                headStyles: { fillColor: [46, 125, 50] },
                columnStyles: {
                    0: { cellWidth: 10, halign: 'center' },
                    1: { cellWidth: 30 },
                    2: { cellWidth: 40 },
                    3: { cellWidth: 'auto', cellPadding: 2 },
                    4: { cellWidth: 30, halign: 'right' }
                },
                styles: { overflow: 'linebreak', fontSize: 10 }
            });
            finalY = doc.lastAutoTable.finalY + 10;
        } else {
            doc.setFontSize(10); doc.setFont("helvetica", "italic"); doc.setTextColor(100);
            doc.text("(Tidak ada transaksi pengembalian bulan ini)", 14, finalY + 5);
            finalY += 15;
        }

        // --- TABEL BUKU HILANG ---
        doc.setFontSize(12); doc.setFont("helvetica", "bold"); doc.setTextColor(0);
        doc.text("C. Daftar Buku Hilang", 14, finalY);
        finalY += 5;

        if (rowsHilang.length > 0) {
            doc.autoTable({
                startY: finalY,
                head: [['No', 'Tanggal', 'Kode Buku', 'Keterangan', 'Ganti Rugi + Denda']],
                body: rowsHilang,
                theme: 'grid',
                margin: { left: 14, right: 14 },
                headStyles: { fillColor: [198, 40, 40] },
                columnStyles: {
                    0: { cellWidth: 10, halign: 'center' },
                    1: { cellWidth: 30 },
                    2: { cellWidth: 40 },
                    3: { cellWidth: 'auto', cellPadding: 2 },
                    4: { cellWidth: 35, halign: 'right' }
                },
                styles: { overflow: 'linebreak', fontSize: 10 }
            });
            finalY = doc.lastAutoTable.finalY + 10;
        } else {
            doc.setFontSize(10); doc.setFont("helvetica", "italic"); doc.setTextColor(100);
            doc.text("(Tidak ada laporan buku hilang bulan ini)", 14, finalY + 5);
            finalY += 15;
        }

        // --- SUMMARY ---
        if (finalY > 250) { doc.addPage(); finalY = 20; }

        doc.setDrawColor(200); doc.setFillColor(245, 247, 250);
        doc.rect(14, finalY, 180, 30, 'FD'); // Box summary

        doc.setFontSize(11); doc.setFont("helvetica", "bold"); doc.setTextColor(0);
        doc.text("Ringkasan Keuangan", 19, finalY + 8);

        doc.setFontSize(10); doc.setFont("helvetica", "normal");
        doc.text("Total Denda Bulan Ini:", 19, finalY + 18);

        doc.setFontSize(12); doc.setFont("helvetica", "bold"); doc.setTextColor(198, 40, 40);
        doc.text(formatRupiah(totalDendaBulanIni), 194, finalY + 18, { align: 'right' });

        doc.save(`Laporan_${monthName}_${year}.pdf`);
    }

    // --- Copy ID Feature ---
    window.copyToClipboard = function(text) {
        navigator.clipboard.writeText(text).then(() => {
            const toast = document.createElement("div");
            toast.className = "fixed bottom-4 left-1/2 transform -translate-x-1/2 bg-gray-800 text-white px-4 py-2 rounded shadow-lg text-sm z-50 animate-bounce";
            toast.innerText = "ID Disalin";
            document.body.appendChild(toast);
            setTimeout(() => toast.remove(), 1500);
        });
    }

    // --- Init Load ---
    loadDaftarPinjam();

});