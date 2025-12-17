document.addEventListener("DOMContentLoaded", () => {
    const ebookBtn = document.getElementById("tab-ebook");
    const historyBtn = document.getElementById("tab-history");
    const searchInput = document.getElementById("search-input");
    const searchBtn = document.getElementById("search-button");
    const bookContainer = document.getElementById('book-list-container');
    const historyContainer = document.getElementById("history-container");
    const filterOptions = document.getElementById("jenis-pinjam-options");
    const sectionTitle = document.querySelector("#book-section-wrapper h2"); // Judul Section

    let activeTab = 'ebook';
    let historyStatusFilter = "";

    // ==========================================
    // 1. LOAD BOOKS (TAMPILAN PERSIS EBOOK)
    // ==========================================
    async function loadBooks(searchQuery = '') {
        // UBAH CONTAINER JADI GRID (Sama seperti Ebook)
        bookContainer.className = "grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4 md:gap-6 min-h-[300px] py-4 px-2";
        
        bookContainer.innerHTML = '<p class="col-span-full w-full text-center text-gray-500 mt-10"><i class="fas fa-spinner fa-spin"></i> Memuat daftar buku...</p>';

        let url = '/books';
        const params = new URLSearchParams();

        if (searchQuery) params.append('search', searchQuery);
        
        // Filter Buku Fisik
        params.append('type', 'Buku Fisik'); 
        params.append('limit', 50); // Load lebih banyak karena grid

        url += '?' + params.toString();

        try {
            const res = await fetch(url);
            if (!res.ok) throw new Error("HTTP error " + res.status);
            const books = await res.json();

            bookContainer.innerHTML = '';
            
            if (!books || books.length === 0) {
                bookContainer.innerHTML = `
                    <div class="col-span-full w-full flex flex-col items-center justify-center py-20 text-gray-500 min-h-[300px]">
                        <div class="bg-gray-100 p-6 rounded-full mb-4 shadow-inner">
                            <i class="fas fa-search text-5xl text-gray-300"></i>
                        </div>
                        <h3 class="text-xl md:text-2xl font-bold text-gray-600 mb-2">Buku Tidak Ditemukan</h3>
                        <p class="text-sm text-gray-400">Coba kata kunci lain.</p>
                    </div>`;
                return;
            }

            books.forEach(book => {
                const card = document.createElement('div');
                
                // --- STYLE KARTU PERSIS EBOOK (Mobile Optimized) ---
                card.className = 'bg-white rounded-xl shadow-md hover:shadow-2xl transition-all duration-300 cursor-pointer group flex flex-col overflow-hidden w-full aspect-[2/3.2] relative border border-gray-100';

                card.addEventListener('click', () => {
                    window.location.href = `/buka_buku_member.html?id=${book.id}`;
                });

                // A. LOGIKA LABEL TIPE
                let labelType = 'Buku Fisik';
                let labelIcon = '<i class="fas fa-book mr-1"></i>';
                let labelColor = 'bg-indigo-600'; 

                if (book.type === 'Fisik & Ebook') {
                    labelType = 'Fisik & Ebook';
                    labelIcon = '<i class="fas fa-layer-group mr-1"></i>';
                    labelColor = 'bg-purple-600';
                }

                // C. COVER HTML (Height 72%)
                let coverSrc = book.coverFile ? `/${book.coverFile}` : '/img/default_book.png';
                
                const coverHTML = `
                <div class="relative w-full h-[75%] overflow-hidden bg-gray-900 group-hover:brightness-110 transition">
                    <div class="absolute inset-0 bg-cover bg-center blur-md opacity-60 scale-125" 
                         style="background-image: url('${coverSrc}');">
                    </div>
                    
                    <div class="relative z-10 h-full w-full flex items-center justify-center p-3">
                        <img src="${coverSrc}" alt="${book.title}" 
                             class="h-full w-auto max-w-full object-contain shadow-lg rounded-sm transform group-hover:scale-105 transition duration-500"
                             onerror="this.src='/img/default_book.png'">
                    </div>
                    
                    <div class="absolute top-2 left-2 z-20">
                        <span class="px-2 py-1 rounded-lg text-[10px] md:text-xs font-bold ${labelColor} text-white backdrop-blur-sm border border-white/20 shadow-sm flex items-center">
                            ${labelIcon}${labelType}
                        </span>
                    </div>
                </div>`;

                // D. GENRE BADGES (Font Mobile: text-[10px])
                let genreBadges = '';
                if (book.genre) {
                    const genresList = book.genre.split(',').map(s => s.trim());
                    const displayGenres = genresList.slice(0, 2); 
                    
                    displayGenres.forEach(g => {
                        genreBadges += `
                            <span class="text-[10px] md:text-[11px] font-semibold px-1.5 py-0.5 rounded-md bg-indigo-50 text-indigo-700 border border-indigo-100">
                                ${g}
                            </span>`;
                    });

                    if (genresList.length > 2) {
                        genreBadges += `<span class="text-[10px] px-1 py-0.5 text-gray-400">+${genresList.length - 2}</span>`;
                    }
                }

                // E. TEXT CONTENT (Height 28% - Layout Persis Ebook)
                // Judul: text-[15px], Penulis: text-[13px]
                card.innerHTML = `
                    ${coverHTML}
                    <div class="h-[33%] w-full px-2 py-1 flex flex-col justify-center items-center bg-white text-center">
                        
                        <div class="flex-shrink-0 mb-0.5 w-full flex justify-center overflow-hidden opacity-90">
                            ${genreBadges}
                        </div>
                        
                        <div class="w-full min-h-[35px] flex items-center justify-center mb-0.5">
                            <h3 class="font-bold text-gray-800 leading-tight text-[15px] md:text-base group-hover:text-indigo-600 transition w-full line-clamp-2 px-0.5" title="${book.title}">
                                ${book.title}
                            </h3>
                        </div>
                        
                        <div class="flex-shrink-0 w-full">
                            <p class="text-[13px] md:text-sm text-gray-500 font-medium truncate w-full px-1">
                                <i class="fas fa-user text-[11px] mr-1 opacity-60"></i>${book.author || '-'}
                            </p>
                        </div>
                    </div>
                `;

                bookContainer.appendChild(card);
            });

        } catch (err) {
            console.error("Load books error:", err);
            bookContainer.innerHTML = '<p class="col-span-full text-center text-red-500">Gagal memuat buku.</p>';
        }
    }

    // ==========================================
    // 2. LOAD HISTORY (TETAP SAMA - SUDAH RESPONSIVE)
    // ==========================================
    async function loadHistory(searchQuery = '') {
        historyContainer.innerHTML = '<p class="text-center text-gray-500 py-8"><i class="fas fa-spinner fa-spin"></i> Memuat riwayat...</p>';
        try {
            const res = await fetch('/api/riwayat-pinjam');
            if (!res.ok) throw new Error("Gagal mengambil data");

            const history = await res.json();
            historyContainer.innerHTML = '';

            if (!history || history.length === 0) {
                historyContainer.innerHTML = `
                    <div class="flex flex-col items-center justify-center py-10 text-gray-400">
                        <i class="fas fa-history text-4xl mb-2"></i>
                        <p>Belum ada riwayat transaksi.</p>
                    </div>`;
                return;
            }

            const filtered = history.filter(item =>
                item.bookTitle.toLowerCase().includes(searchQuery.toLowerCase()) ||
                item.id.toString().includes(searchQuery)
            );

            if (filtered.length === 0) {
                historyContainer.innerHTML = '<p class="text-center text-gray-500 py-10">Tidak ditemukan di riwayat.</p>';
                return;
            }

            filtered.forEach(item => {
                const card = document.createElement('div');
                card.className = 'bg-white p-4 rounded-xl shadow-sm border border-gray-200 hover:shadow-md transition flex flex-col md:flex-row gap-4 relative';
                
                const currentStatus = item.status ? item.status.toUpperCase() : "";
                card.setAttribute("data-status", currentStatus);

                // --- WRAPPER KIRI ---
                const contentWrapper = document.createElement('div');
                contentWrapper.className = 'flex flex-row gap-4 flex-1 min-w-0';

                // Gambar (Style Baru)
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

                // Info Text
                const info = document.createElement('div');
                info.className = 'flex flex-col gap-1 flex-1';

                let headerHtml = `
                    <div class="flex items-center gap-2 mb-2 flex-wrap">
                        <div class="flex items-center bg-gray-100 text-gray-700 text-xs md:text-sm font-bold px-3 py-1.5 rounded-lg border border-gray-300 shadow-sm">
                            <span class="mr-2">ID: #${item.id}</span>
                            <button onclick="copyToClipboard('${item.id}')" class="text-gray-500 hover:text-indigo-600"><i class="far fa-copy"></i></button>
                        </div>
                        ${getStatusBadge(currentStatus)}
                    </div>
                    <h3 class="text-base md:text-xl font-bold text-gray-800 leading-tight line-clamp-2 mt-1">${item.bookTitle}</h3>
                `;
if (item.bookCode && (currentStatus === 'DIPINJAM' || currentStatus === 'HILANG')) {
    headerHtml += `<div class="text-sm text-gray-500 mt-1">Kode Buku: ${item.bookCode}</div>`;
}

// Jika bookCodeHistory adalah array, join dulu jadi string
if (item.bookCodeHistory && (currentStatus === 'DIKEMBALIKAN')) {
    let historyCodes = Array.isArray(item.bookCodeHistory) ? item.bookCodeHistory.join(", ") : item.bookCodeHistory;
    headerHtml += `<div class="text-sm text-gray-500 mt-1">Kode Buku: ${historyCodes}</div>`;
}


                const fmtDate = (dateStr) => dateStr ? new Date(dateStr).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }) : "-";
                
                let timelineHtml = `<div class="mt-2 text-xs text-gray-600 space-y-1">`;
                if(currentStatus === 'DIAJUKAN') timelineHtml += `<p><i class="far fa-clock w-4"></i> Diajukan: <b>${fmtDate(item.dateRequested)}</b></p>`;
                else if (currentStatus === 'DIPINJAM') {
                    timelineHtml += `<p class="text-indigo-600"><i class="fas fa-hand-holding w-4"></i> Dipinjam: <b>${fmtDate(item.dateBorrowed)}</b></p>`;
                    timelineHtml += `<p class="text-gray-500"><i class="fas fa-flag-checkered w-4"></i> Batas: <b>${fmtDate(item.dateDue)}</b></p>`;
                } else if (currentStatus === 'DIKEMBALIKAN') timelineHtml += `<p class="text-green-600"><i class="fas fa-check-circle w-4"></i> Kembali: <b>${fmtDate(item.dateReturned)}</b></p>`;
                else timelineHtml += `<p>Update: <b>${fmtDate(item.dateRejected || item.dateCanceled || item.dateLost || item.dateRequested)}</b></p>`;

                if (item.fineTotal > 0) {
                    timelineHtml += `<div class="mt-1 inline-flex items-center gap-1 text-red-600 font-bold bg-red-50 px-2 py-0.5 rounded text-[10px]"><i class="fas fa-exclamation-circle"></i> Denda: Rp ${Number(item.fineTotal).toLocaleString("id-ID")}</div>`;
                }
                timelineHtml += `</div>`;

                info.innerHTML = headerHtml + timelineHtml;
                contentWrapper.appendChild(info);
                card.appendChild(contentWrapper);

                // Actions
                const actionsDiv = document.createElement("div");
                actionsDiv.className = "flex flex-row md:flex-col gap-2 w-full md:w-auto md:min-w-[120px] justify-end md:justify-center mt-2 md:mt-0 border-t md:border-t-0 md:border-l border-gray-100 pt-2 md:pt-0 md:pl-4";
                let hasAction = false;

                if (currentStatus === 'DIAJUKAN') {
                    const cancelBtn = createActionButton('Batalkan', 'bg-red-600 text-white hover:bg-red-700 shadow-md border border-red-700', 'fas fa-times', async () => {
                        if (confirm('Batalkan pengajuan ini?')) await handleCancel(item.id);
                    });
                    actionsDiv.appendChild(cancelBtn);
                    hasAction = true;
                }
                if (currentStatus === 'DIKEMBALIKAN' || currentStatus === 'HILANG' || item.fineTotal > 0) {
                    const invoiceBtn = createActionButton('Invoice', 'bg-indigo-100 text-indigo-600 hover:bg-indigo-200', 'fas fa-file-invoice', () => generateInvoice(item));
                    actionsDiv.appendChild(invoiceBtn);
                    hasAction = true;
                }

                if (hasAction) card.appendChild(actionsDiv);
                historyContainer.appendChild(card);
            });

            if (historyStatusFilter) applyStatusFilter();
        } catch (err) {
            console.error(err);
            historyContainer.innerHTML = '<p class="text-center text-red-500">Gagal memuat riwayat.</p>';
        }
    }

    // --- Helpers ---
    function getStatusBadge(status) {
        let colorClass = "bg-gray-100 text-gray-600 border-gray-200";
        if (status === 'DIAJUKAN') colorClass = "bg-yellow-100 text-yellow-700 border-yellow-300";
        else if (status === 'DISETUJUI') colorClass = "bg-blue-100 text-blue-700 border-blue-300";
        else if (status === 'DIPINJAM') colorClass = "bg-indigo-100 text-indigo-700 border-indigo-300";
        else if (status === 'DIKEMBALIKAN') colorClass = "bg-green-100 text-green-700 border-green-300";
        else if (status === 'DITOLAK') colorClass = "bg-red-100 text-red-700 border-red-300";
        else if (status === 'DIBATALKAN') colorClass = "bg-orange-100 text-orange-700 border-orange-300";
        else if (status === 'HILANG') colorClass = "bg-gray-800 text-white border-black";
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wide border ${colorClass}">${status}</span>`;
    }

    function createActionButton(text, classes, icon, onClick) {
        const btn = document.createElement("button");
        btn.className = `flex-1 md:flex-none w-full px-3 py-2 rounded text-xs font-bold transition flex items-center justify-center gap-2 ${classes}`;
        btn.innerHTML = `<i class="${icon}"></i> ${text}`;
        btn.onclick = (e) => { e.stopPropagation(); onClick(); };
        return btn;
    }

    async function handleCancel(id) {
        try {
            const res = await fetch(`/api/member/riwayat-pinjam/${id}`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({}) });
            if (res.ok) { alert('Peminjaman dibatalkan'); loadHistory(searchInput.value.trim()); }
            else alert('Gagal membatalkan.');
        } catch (err) { alert('Kesalahan koneksi'); }
    }

    window.copyToClipboard = function(text) {
        navigator.clipboard.writeText(text).then(() => {
            const toast = document.createElement("div");
            toast.className = "fixed bottom-4 left-1/2 transform -translate-x-1/2 bg-gray-800 text-white px-4 py-2 rounded shadow-lg text-sm z-50 animate-bounce";
            toast.innerText = "ID Disalin: " + text;
            document.body.appendChild(toast);
            setTimeout(() => toast.remove(), 2000);
        });
    }

    // ==========================================
    // 3. FILTER LOGIC
    // ==========================================
    const filterButtons = document.querySelectorAll("#jenis-pinjam-options button");
    filterButtons.forEach(btn => {
        btn.addEventListener("click", () => {
            filterButtons.forEach(b => {
                b.classList.remove("ring-2", "ring-indigo-500", "bg-indigo-100");
                b.classList.add("bg-gray-200");
            });
            btn.classList.add("ring-2", "ring-indigo-500", "bg-indigo-100");
            btn.classList.remove("bg-gray-200");
            historyStatusFilter = btn.dataset.status || "";
            applyStatusFilter();
        });
    });

    function applyStatusFilter() {
        const cards = historyContainer.querySelectorAll("div[data-status]");
        cards.forEach(card => {
            const status = card.getAttribute("data-status");
            if (historyStatusFilter === "" || status === historyStatusFilter) {
                card.classList.remove("hidden");
                card.classList.add("flex");
            } else {
                card.classList.add("hidden");
                card.classList.remove("flex");
            }
        });
    }

    // ==========================================
    // 4. TAB CONTROL
    // ==========================================
    function resetTabs() {
        ebookBtn.className = "px-4 py-2 border-b-2 border-transparent text-gray-700 hover:text-indigo-600 hover:border-indigo-600 transition-colors duration-200 font-medium";
        historyBtn.className = "px-4 py-2 border-b-2 border-transparent text-gray-700 hover:text-indigo-600 hover:border-indigo-600 transition-colors duration-200 font-medium";
        bookContainer.classList.add("hidden");
        historyContainer.classList.add("hidden");
        filterOptions.classList.add("hidden");
        // Hapus class flex/overflow horizontal jika pindah tab (karena container di-reset di loadBooks)
    }

    function activateTab(tab) {
        resetTabs();
        searchInput.value = '';

        if (tab === 'ebook') {
            activeTab = 'ebook';
            ebookBtn.className = "px-4 py-2 border-b-2 border-indigo-600 text-indigo-600 font-bold transition-all";
            searchInput.placeholder = "Cari Judul Buku Fisik...";
            bookContainer.classList.remove("hidden");
            if(sectionTitle) sectionTitle.innerHTML = "Koleksi Buku Fisik Perpustakaan";
            
            // Re-load books to reset grid layout
            loadBooks();
        }
        else if (tab === 'history') {
            activeTab = 'history';
            historyBtn.className = "px-4 py-2 border-b-2 border-indigo-600 text-indigo-600 font-bold transition-all";
            searchInput.placeholder = "Cari Berdasarkan Judul / ID...";
            historyContainer.classList.remove("hidden");
            filterOptions.classList.remove("hidden");
            if(sectionTitle) sectionTitle.innerHTML = "Riwayat Peminjaman Buku";

            loadHistory();
        }
    }

    ebookBtn.addEventListener('click', () => activateTab('ebook'));
    historyBtn.addEventListener('click', () => activateTab('history'));

    searchBtn.addEventListener('click', () => {
        if(activeTab === 'ebook') loadBooks(searchInput.value.trim());
        else loadHistory(searchInput.value.trim());
    });
    searchInput.addEventListener('keyup', e => { 
        if (e.key === 'Enter') {
            if(activeTab === 'ebook') loadBooks(searchInput.value.trim());
            else loadHistory(searchInput.value.trim());
        }
    });

    // Init
    activateTab('ebook');
});

// ==========================================
// 5. GENERATE INVOICE PDF
// ==========================================
async function generateInvoice(item) {
    const { jsPDF } = window.jspdf;
    const doc = new jsPDF();
    const pageWidth = doc.internal.pageSize.getWidth();
    const fmt = (d) => d ? new Date(d).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' }) : "-";
    const formatRupiah = (num) => "Rp " + Number(num).toLocaleString("id-ID");

    doc.setFillColor(79, 70, 229); 
    doc.rect(0, 0, pageWidth, 40, 'F');
    doc.setTextColor(255, 255, 255);
    doc.setFontSize(22);
    doc.text("INVOICE PEMINJAMAN", 14, 25);
    doc.setFontSize(10);
    doc.text("Libra | Library Area System", 14, 32);
    doc.text(`Dicetak: ${fmt(new Date())}`, pageWidth - 14, 32, { align: 'right' });

    doc.setTextColor(0, 0, 0);
    doc.setFontSize(12);
    doc.text("Detail Transaksi", 14, 50);

    const bodyData = [
        ["ID Transaksi", `#${item.id}`],
        ["Judul Buku", item.bookTitle],
        ["Kode Buku", item.bookCodeHistory],
        ["Status Akhir", item.status],
        ["Tanggal Diajukan", fmt(item.dateRequested)],
        ["Tanggal Dipinjam", fmt(item.dateBorrowed)],
        ["Batas Pengembalian", fmt(item.dateDue)],
        ["Tanggal Dikembalikan", fmt(item.dateReturned) || (item.dateLost ? `${fmt(item.dateLost)} (Hilang)` : "-")],
    ];

    doc.autoTable({
        startY: 55,
        body: bodyData,
        theme: 'plain',
        styles: { fontSize: 10, cellPadding: 2 },
        columnStyles: { 0: { fontStyle: 'bold', cellWidth: 50 }, 1: { cellWidth: 'auto' } }
    });

    let finalY = doc.lastAutoTable.finalY + 10;
    doc.setFontSize(12);
    doc.text("Rincian Biaya", 14, finalY);

    const fineData = [ ["Total Denda / Ganti Rugi", formatRupiah(item.fineTotal)] ];
    doc.autoTable({
        startY: finalY + 5,
        head: [['Deskripsi', 'Jumlah']],
        body: fineData,
        theme: 'grid',
        headStyles: { fillColor: [220, 220, 220], textColor: [0, 0, 0] },
        styles: { fontSize: 10, cellPadding: 3 },
        columnStyles: { 0: { cellWidth: 'auto' }, 1: { cellWidth: 50, halign: 'right', fontStyle: 'bold' } }
    });

    finalY = doc.lastAutoTable.finalY + 20;
    doc.setFontSize(10);
    doc.setTextColor(100);
    doc.text("Terima kasih telah menggunakan layanan perpustakaan kami.", 14, finalY);
    doc.save(`Invoice_Libra_${item.id}.pdf`);
}