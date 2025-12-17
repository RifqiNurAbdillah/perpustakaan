document.addEventListener("DOMContentLoaded", () => {
    // --- Elements ---
    const ebookBtn = document.getElementById("tab-ebook");
    const historyBtn = document.getElementById("tab-history");
    const searchInput = document.getElementById("search-input");
    const searchBtn = document.getElementById("search-button");
    const searchContainer = document.getElementById("search-container");
    
    const bookContainer = document.getElementById('book-list-container');
    const historyContainer = document.getElementById("history-container");
    const pageTitle = document.getElementById("page-title");

    let activeTab = 'ebook';
    let currentSearch = '';

   // ==========================================
    // 1. RENDER BOOKS (STYLE DASHBOARD MEMBER EXACT COPY)
    // ==========================================
    function renderBooks(books) {
        bookContainer.innerHTML = '';

        if (!books || books.length === 0) {
            bookContainer.innerHTML = `
                <div class="col-span-full w-full flex flex-col items-center justify-center py-20 text-gray-500 min-h-[300px] animate-fade-in">
                    <div class="bg-gray-100 p-6 rounded-full mb-4 shadow-inner">
                        <i class="fas fa-search text-5xl text-gray-300"></i>
                    </div>
                    <h3 class="text-xl md:text-2xl font-bold text-gray-600 mb-2">Ebook Tidak Ditemukan</h3>
                    <p class="text-sm text-gray-400">Coba kata kunci lain.</p>
                </div>`;
            return;
        }

        books.forEach(book => {
            const card = document.createElement('div');
            
            // STYLE KARTU: aspect-[2/3.2] agar muat font besar
            card.className = 'bg-white rounded-xl shadow-md hover:shadow-2xl transition-all duration-300 cursor-pointer group flex flex-col overflow-hidden w-[35vw] sm:w-[24vw] md:w-[18vw] lg:w-[14vw] aspect-[2/3.2] relative border border-gray-100';
            
            card.addEventListener('click', () => {
                window.location.href = `/buka_buku_member.html?id=${book.id}`;
            });

            // A. LABEL TIPE BUKU
            let labelType = 'Ebook';
            let labelIcon = '<i class="fas fa-tablet-alt mr-1"></i>';
            let labelColor = 'bg-blue-600';

            if (book.type === 'Fisik & Ebook') {
                labelType = 'Fisik & Ebook';
                labelIcon = '<i class="fas fa-layer-group mr-1"></i>';
                labelColor = 'bg-purple-600';
            }

            // B. COVER
            let coverSrc = book.coverFile ? `/${book.coverFile}` : '/img/default_book.png';
            
            // UBAH: Font Label Tipe jadi text-[10px] (Mobile)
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

            // C. GENRE BADGES (Font Mobile: text-[10px])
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
                    genreBadges += ` <span class="text-[10px] md:text-[11px] font-semibold px-1.5 py-0.5 rounded-md bg-indigo-50 text-indigo-700 border border-indigo-100">
                    +${genresList.length - 2}</span>`;
                }
            }

            // D. TEXT CONTENT (Area 28%)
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
    }

    // ==========================================
    // 2. LOAD BOOKS (API)
    // ==========================================
    async function loadBooks() {
        bookContainer.innerHTML = `
            <div class="col-span-full w-full text-center text-gray-400 mt-10">
                <i class="fas fa-spinner fa-spin text-3xl mb-3"></i>
                <p>Memuat koleksi...</p>
            </div>`;

        const params = new URLSearchParams();
        if (currentSearch) params.append('search', currentSearch);
        
        // 🔥 FILTER EBOOK ONLY
        params.append('type', 'Ebook'); 

        try {
            const res = await fetch('/books?' + params.toString());
            if (!res.ok) throw new Error("Gagal load buku");
            let books = await res.json();
            if (!books) books = []; 

            renderBooks(books);

        } catch (err) {
            console.error(err);
            bookContainer.innerHTML = `
                <div class="col-span-full w-full flex flex-col items-center justify-center py-10 text-gray-400">
                    <i class="fas fa-wifi text-6xl mb-4 text-red-200"></i>
                    <h3 class="text-lg font-bold text-gray-500">Terjadi Kesalahan Koneksi</h3>
                </div>`;
        }
    }

    // ==========================================
    // 3. LOAD HISTORY (API)
    // ==========================================
    async function loadHistory() {
        historyContainer.innerHTML = '<p class="text-center text-gray-500 mt-10"><i class="fas fa-spinner fa-spin"></i> Memuat riwayat...</p>';
        
        try {
            const res = await fetch('/api/ebook/history');
            if (!res.ok) throw new Error("Gagal load history");
            const history = await res.json();

            historyContainer.innerHTML = '';
            if(!history || history.length === 0){
                historyContainer.innerHTML = `
                    <div class="w-full flex flex-col items-center justify-center py-20 text-gray-400">
                        <i class="fas fa-history text-5xl mb-3 text-indigo-100"></i>
                        <p>Belum ada riwayat baca.</p>
                    </div>`;
                return;
            }

            // Client Side Search untuk History
            const filtered = history.filter(item => 
                item.title.toLowerCase().includes(currentSearch.toLowerCase())
            );

            if (filtered.length === 0) {
                historyContainer.innerHTML = '<p class="text-center text-gray-500 py-10">Tidak ditemukan di riwayat.</p>';
                return;
            }

            filtered.forEach(item => {
                const card = document.createElement("div");
                card.className = "bg-white p-3 md:p-4 rounded-xl shadow-sm border border-gray-100 flex flex-row gap-4 items-center relative group hover:shadow-md transition";

                const openReader = () => { window.location.href = `/baca_buku?id=${item.bookId}`; };

                // IMAGE WRAPPER - STYLE SAMA DENGAN DASHBOARD (BURAM + CONTAIN)
                // Ukuran tetap kecil (w-20 h-28) tapi style dalamnya mengikuti dashboard
                const imgWrap = document.createElement('div');
                imgWrap.className = "w-20 h-28 md:w-24 md:h-36 flex-shrink-0 rounded-lg overflow-hidden bg-gray-900 cursor-pointer relative shadow-sm";
                imgWrap.onclick = openReader;
                
                const coverSrc = item.coverFile ? "/" + item.coverFile : "/img/default_book.png";
                
                imgWrap.innerHTML = `
                    <div class="absolute inset-0 bg-cover bg-center blur-sm opacity-60 scale-125" 
                         style="background-image: url('${coverSrc}');">
                    </div>
                    <div class="relative z-10 h-full w-full flex items-center justify-center p-1">
                        <img src="${coverSrc}" class="h-full w-auto max-w-full object-contain shadow-sm rounded-sm transform hover:scale-105 transition duration-500">
                    </div>
                `;
                
                card.appendChild(imgWrap);

                // TEXT INFO
                const info = document.createElement("div");
                info.className = "flex flex-col gap-1 flex-1 cursor-pointer";
                info.onclick = openReader;

                info.innerHTML = `
                    <h3 class="font-bold text-base md:text-lg text-gray-800 hover:text-indigo-600 transition line-clamp-2">${item.title}</h3>
                    <p class="text-xs text-gray-500"><i class="far fa-clock mr-1"></i> Terakhir dibaca: ${item.dateLastRead}</p>
                    <div class="mt-2 inline-flex items-center text-xs font-bold text-indigo-600 bg-indigo-50 px-3 py-1.5 rounded-md border border-indigo-100 w-fit">
                        <i class="fas fa-bookmark mr-1.5"></i> Lanjut Hal. ${item.lastPage}
                    </div>
                `;
                card.appendChild(info);

                // DELETE BUTTON
                const delBtn = document.createElement("button");
                delBtn.innerHTML = '<i class="fas fa-trash-alt"></i>';
                delBtn.className = "absolute top-4 right-4 text-red-500 bg-red-50 hover:bg-red-600 hover:text-white transition-all duration-200 p-2 rounded-full shadow-sm border border-red-100 hover:border-red-600";delBtn.onclick = async (e) => {
                    e.stopPropagation();
                    if(!confirm("Hapus dari riwayat?")) return;
                    await fetch(`/api/ebook/history?id=${item.id}`, { method: 'DELETE' });
                    loadHistory();
                };
                card.appendChild(delBtn);

                historyContainer.appendChild(card);
            });

        } catch(err) {
            console.error(err);
            historyContainer.innerHTML = '<p class="text-center text-red-400">Gagal memuat data.</p>';
        }
    }


    // ==========================================
    // 4. TAB & SEARCH CONTROL
    // ==========================================
    function switchTab(tabName) {
        activeTab = tabName;
        
        // Reset UI Buttons
        ebookBtn.className = "px-4 py-2 border-b-2 border-transparent text-gray-500 hover:text-gray-700 transition-all font-medium text-sm md:text-base";
        historyBtn.className = "px-4 py-2 border-b-2 border-transparent text-gray-500 hover:text-gray-700 transition-all font-medium text-sm md:text-base";
        
        bookContainer.classList.add("hidden");
        historyContainer.classList.add("hidden");
        
        // Reset Search saat pindah tab (opsional, agar bersih)
        searchInput.value = '';
        currentSearch = '';

        if (tabName === 'ebook') {
            ebookBtn.className = "px-4 py-2 border-b-2 border-indigo-600 text-indigo-600 font-bold transition-all text-sm md:text-base";
            bookContainer.classList.remove("hidden");
            // Tampilkan Search Container
            searchContainer.classList.remove("hidden");
            searchContainer.classList.add("flex");
            
            pageTitle.innerHTML = 'Koleksi Ebook';
            loadBooks();
        } else {
            historyBtn.className = "px-4 py-2 border-b-2 border-indigo-600 text-indigo-600 font-bold transition-all text-sm md:text-base";
            historyContainer.classList.remove("hidden");
            // Sembunyikan Search Container (Sesuai request agar sama seperti sebelumnya saat tab history diklik)
            searchContainer.classList.add("hidden");
            searchContainer.classList.remove("flex");

            pageTitle.innerHTML = 'Riwayat Bacaan Anda';
            loadHistory();
        }
    }

    function performSearch() {
        currentSearch = searchInput.value.trim();

        if (activeTab === 'ebook') {
            loadBooks();
        } 
        // Note: Search di history sebenarnya disembunyikan UI-nya, 
        // tapi logic-nya tetap ada jika nanti di-enable kembali.
    }

    // Events
    ebookBtn.addEventListener('click', () => switchTab('ebook'));
    historyBtn.addEventListener('click', () => switchTab('history'));
    
    searchBtn.addEventListener('click', performSearch);
    searchInput.addEventListener('keyup', (e) => { if (e.key === 'Enter') performSearch(); });

    // Init
    switchTab('ebook');
});