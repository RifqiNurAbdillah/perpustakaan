console.log("Admin.js loaded (Infinite Scroll + Member Style)");

// --- Global State ---
let currentFilters = {
    search: '',
    type: '',
    category: '',
    genre: [] 
};

let currentPage = 1;
let isLoading = false;
let hasMore = true; // Penanda apakah masih ada data di server
let observer; // Instance IntersectionObserver

document.addEventListener("DOMContentLoaded", () => {
    const container = document.getElementById('book-list-container');
    const searchInput = document.getElementById('search-input');
    const searchBtn = document.getElementById('search-button');
    const addBookForm = document.getElementById("add-book-form");

    // Filter Elements
    const filterBtn = document.getElementById('filter-button');
    const filterDropdown = document.getElementById('filter-dropdown');
    const currentFilterText = document.getElementById('current-filter-text');
    const jenisBukuOptions = document.getElementById('jenis-buku-options');
    const kategoriBukuOptions = document.getElementById('kategori-buku-options');
    const genreBukuOptions = document.getElementById('genre-buku-options');
    const customGenreInput = document.getElementById('custom-genre-input');
    const addGenreBtn = document.getElementById('add-genre-btn');

    // Toggle Add Book Bar
    const addBar = document.getElementById('add-book-bar-container');
    const toggleAddBtn = document.getElementById('toggle-add-bar-btn');
    const cancelAddBtn = document.getElementById('cancel-add-btn');

    // --- SETUP INFINITE SCROLL OBSERVER ---
    // Observer ini memantau elemen "spinner" di bawah daftar.
    observer = new IntersectionObserver((entries) => {
        const entry = entries[0];
        // Jika spinner terlihat, tidak sedang loading, dan masih ada data
        if (entry.isIntersecting && !isLoading && hasMore) {
            console.log("Scroll detected, loading next page...");
            currentPage++;
            loadBooks(false); // False = Mode Append (tambah ke bawah)
        }
    }, {
        root: null, // Viewport
        rootMargin: '200px', // Load 200px sebelum mentok bawah
        threshold: 0.1
    });

    // --- LOGIKA ADD BOOK FORM ---
    if(toggleAddBtn && addBar) {
        toggleAddBtn.addEventListener('click', () => {
            addBar.classList.toggle('show');
            if(addBar.classList.contains('show')) addBar.scrollIntoView({ behavior: 'smooth' });
        });
    }
    if(cancelAddBtn && addBar) {
        cancelAddBtn.addEventListener('click', () => {
            addBar.classList.remove('show');
        });
    }

    if(addBookForm) {
        addBookForm.addEventListener("submit", async (e) => {
            e.preventDefault();
            const formData = new FormData(addBookForm);
            try {
                const res = await fetch("/add-book", { method: "POST", body: formData });
                const data = await res.json();
                if(data.success) {
                    alert("Buku berhasil ditambahkan!");
                    addBookForm.reset();
                    addBar.classList.remove('show');
                    // Reset filter dan reload
                    currentFilters = { search: '', type: '', category: '', genre: [] };
                    loadBooks(true); 
                } else {
                    alert("Gagal: " + data.message);
                }
            } catch(err) {
                console.error(err);
                alert("Error koneksi.");
            }
        });
    }

    // --- LOGIKA FILTER (Active States & Toggle) ---
    if (filterBtn && filterDropdown) {
        filterBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            filterDropdown.classList.toggle('show');
        });
        document.addEventListener('click', (e) => {
            if (!filterBtn.contains(e.target) && !filterDropdown.contains(e.target)) {
                filterDropdown.classList.remove('show');
            }
        });
    }

    function hideAllFilterOptions() {
        if(jenisBukuOptions) jenisBukuOptions.classList.add("hidden");
        if(kategoriBukuOptions) kategoriBukuOptions.classList.add("hidden");
        if(genreBukuOptions) genreBukuOptions.classList.add("hidden");
    }

    if (filterDropdown) {
        filterDropdown.querySelectorAll('a').forEach(a => {
            a.addEventListener('click', (e) => {
                e.preventDefault();
                const filterType = a.dataset.filter;
                filterDropdown.classList.remove('show');
                hideAllFilterOptions();

                if (filterType === "all") {
                    if(currentFilterText) currentFilterText.textContent = "Filter";
                    // Reset State
                    currentFilters.type = '';
                    currentFilters.category = '';
                    currentFilters.genre = [];
                    // Reset UI Active Buttons
                    document.querySelectorAll('.jenis-btn, .kategori-btn').forEach(b => {
                        b.classList.remove('bg-indigo-600', 'text-white', 'border-transparent');
                        b.classList.add('bg-gray-100', 'text-gray-600', 'border-gray-200');
                    });
                    // Reset Genre
                    document.querySelectorAll('.genre-btn:not(.custom-genre-tag)').forEach(b => {
                        b.classList.remove('bg-purple-600', 'text-white', 'border-transparent');
                        b.classList.add('bg-purple-50', 'text-purple-700', 'border-purple-200');
                    });
                    document.querySelectorAll('.custom-genre-tag').forEach(el => el.remove());

                    loadBooks(true);
                } 
                else if (filterType === "jenis_buku") {
                    if(currentFilterText) currentFilterText.textContent = "Jenis Buku";
                    if(jenisBukuOptions) jenisBukuOptions.classList.remove("hidden");
                } 
                else if (filterType === "kategori") {
                    if(currentFilterText) currentFilterText.textContent = "Kategori";
                    if(kategoriBukuOptions) kategoriBukuOptions.classList.remove("hidden");
                } 
                else if (filterType === "genre") {
                    if(currentFilterText) currentFilterText.textContent = "Genre";
                    if(genreBukuOptions) genreBukuOptions.classList.remove("hidden");
                }
            });
        });
    }

    // --- Handler Jenis Buku (Single Select & Active State) ---
    if(jenisBukuOptions) {
        jenisBukuOptions.querySelectorAll('button').forEach(btn => {
            btn.addEventListener('click', () => {
                // Toggle Logic
                if(currentFilters.type === btn.dataset.type) {
                    currentFilters.type = '';
                    btn.classList.remove('bg-indigo-600', 'text-white', 'border-transparent');
                    btn.classList.add('bg-gray-100', 'text-gray-600', 'border-gray-200');
                } else {
                    // Reset others
                    jenisBukuOptions.querySelectorAll('button').forEach(b => {
                        b.classList.remove('bg-indigo-600', 'text-white', 'border-transparent');
                        b.classList.add('bg-gray-100', 'text-gray-600', 'border-gray-200');
                    });
                    currentFilters.type = btn.dataset.type;
                    btn.classList.remove('bg-gray-100', 'text-gray-600', 'border-gray-200');
                    btn.classList.add('bg-indigo-600', 'text-white', 'border-transparent');
                }
                loadBooks(true);
            });
        });
    }

    // --- Handler Kategori (Single Select & Active State) ---
    if(kategoriBukuOptions) {
        kategoriBukuOptions.querySelectorAll('button').forEach(btn => {
            btn.addEventListener('click', () => {
                if(currentFilters.category === btn.dataset.category) {
                    currentFilters.category = '';
                    btn.classList.remove('bg-indigo-600', 'text-white', 'border-transparent');
                    btn.classList.add('bg-gray-100', 'text-gray-600', 'border-gray-200');
                } else {
                    kategoriBukuOptions.querySelectorAll('button').forEach(b => {
                        b.classList.remove('bg-indigo-600', 'text-white', 'border-transparent');
                        b.classList.add('bg-gray-100', 'text-gray-600', 'border-gray-200');
                    });
                    currentFilters.category = btn.dataset.category;
                    btn.classList.remove('bg-gray-100', 'text-gray-600', 'border-gray-200');
                    btn.classList.add('bg-indigo-600', 'text-white', 'border-transparent');
                }
                loadBooks(true);
            });
        });
    }

    // --- Handler Genre (Multi Select & Custom Tags) ---
    function toggleGenre(genreValue, btnElement) {
        const index = currentFilters.genre.indexOf(genreValue);
        if (index > -1) {
            // Hapus / Unselect
            currentFilters.genre.splice(index, 1);
            if(btnElement) {
                btnElement.classList.remove('bg-purple-600', 'text-white', 'border-transparent');
                btnElement.classList.add('bg-purple-50', 'text-purple-700', 'border-purple-200');
            }
        } else {
            // Tambah / Select
            currentFilters.genre.push(genreValue);
            if(btnElement) {
                btnElement.classList.remove('bg-purple-50', 'text-purple-700', 'border-purple-200');
                btnElement.classList.add('bg-purple-600', 'text-white', 'border-transparent');
            }
        }
        loadBooks(true);
    }

    if(genreBukuOptions) {
        // Tombol Genre Preset
        genreBukuOptions.querySelectorAll('.genre-btn').forEach(btn => {
            // Hindari tombol custom yang mungkin dibuat dinamis
            if(btn.id !== 'add-genre-btn' && !btn.classList.contains('custom-genre-tag')) {
                btn.addEventListener('click', () => {
                    toggleGenre(btn.dataset.genre, btn);
                });
            }
        });

        // Custom Genre Logic (Input + Enter)
        const handleCustomGenre = () => {
            const val = customGenreInput.value.trim();
            if (!val) return;

            if (!currentFilters.genre.includes(val)) {
                currentFilters.genre.push(val);
                
                // Buat tombol visual sementara
                const newBtn = document.createElement('button');
                newBtn.className = 'custom-genre-tag genre-btn px-4 py-1.5 bg-purple-600 text-white border border-transparent rounded-full hover:bg-purple-700 transition text-xs mr-2 mb-2 flex items-center gap-1';
                newBtn.innerHTML = `${val} <i class="fas fa-times ml-1 text-[10px]"></i>`;
                newBtn.dataset.genre = val;
                
                // Insert sebelum input container
                const inputWrapper = customGenreInput.parentElement;
                genreBukuOptions.insertBefore(newBtn, inputWrapper);

                // Event hapus saat diklik
                newBtn.addEventListener('click', () => {
                    const idx = currentFilters.genre.indexOf(val);
                    if (idx > -1) currentFilters.genre.splice(idx, 1);
                    newBtn.remove();
                    loadBooks(true);
                });

                loadBooks(true);
            }
            customGenreInput.value = '';
        };

        if(addGenreBtn) addGenreBtn.addEventListener('click', handleCustomGenre);
        if(customGenreInput) customGenreInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') handleCustomGenre();
        });
    }

// ==========================================
    // 3. MAIN FUNCTION: LOAD BOOKS (INFINITE SCROLL)
    // ==========================================
    async function loadBooks(reset = true) {
        if (isLoading) return; 
        isLoading = true;

        const container = document.getElementById('book-list-container');
        
        // 1. Hapus trigger lama (sensor scroll) agar tidak duplikat
        const oldTrigger = document.getElementById('scroll-trigger');
        if (oldTrigger) {
            observer.unobserve(oldTrigger);
            oldTrigger.remove();
        }

        // 2. Jika Reset (Search/Filter baru), bersihkan container & tampilkan loading utama
        if (reset) {
            currentPage = 1;
            hasMore = true;
            container.innerHTML = '<div class="w-full text-center py-20 text-gray-500 col-span-full"><i class="fas fa-spinner fa-spin text-2xl"></i> Memuat...</div>';
        } 
        // 3. [TAMBAHAN BARU] Jika Infinite Scroll (Load More), tambahkan Spinner Kecil di bawah
        else {
            const loadingSpinner = document.createElement('div');
            loadingSpinner.id = 'temp-loading-spinner';
            loadingSpinner.className = "col-span-full w-full text-center py-6 text-indigo-500 font-medium animate-pulse";
            loadingSpinner.innerHTML = `<i class="fas fa-circle-notch fa-spin text-xl mr-2"></i> Sedang memuat buku selanjutnya...`;
            container.appendChild(loadingSpinner);
        }

        currentFilters.search = searchInput.value.trim();
        const params = new URLSearchParams();
        
        params.append('page', currentPage);
        params.append('limit', 10); 

        if (currentFilters.search) params.append('search', currentFilters.search);
        if (currentFilters.type) params.append('type', currentFilters.type);
        if (currentFilters.category) params.append('category', currentFilters.category);
        currentFilters.genre.forEach(g => params.append('genre', g));

        try {
            const res = await fetch('/books?' + params.toString());
            let books = await res.json();
            if (!books) books = [];

            // 4. Hapus Spinner Loading Utama (jika reset)
            if (reset) container.innerHTML = ''; 

            // 5. [TAMBAHAN BARU] Hapus Spinner Kecil (Infinite Scroll) sebelum render
            const tempSpinner = document.getElementById('temp-loading-spinner');
            if (tempSpinner) tempSpinner.remove();

            renderBooks(books);

            // Logika Infinite Scroll:
            if (books.length < 10) {
                hasMore = false;
                if(container.children.length > 0) {
                    const endMsg = document.createElement('div');
                    endMsg.className = "w-full text-center py-6 text-gray-400 text-xs col-span-full italic";
                    endMsg.innerHTML = "— Semua buku telah ditampilkan —";
                    container.appendChild(endMsg);
                }
            } else {
                // Pasang sensor lagi untuk scroll berikutnya
                createScrollTrigger(container);
            }

        } catch (err) {
            console.error(err);
            // Hapus spinner jika error
            const tempSpinner = document.getElementById('temp-loading-spinner');
            if (tempSpinner) tempSpinner.remove();
            
            if(reset) container.innerHTML = '<p class="w-full text-center text-red-500 col-span-full">Gagal memuat data.</p>';
        } finally {
            isLoading = false;
        }
    }

    // Membuat elemen Spinner di bawah daftar untuk dipantau Observer
    function createScrollTrigger(container) {
        const trigger = document.createElement('div');
        trigger.id = 'scroll-trigger';
        // Style: Lebar penuh, tinggi cukup agar mudah ter-trigger
        trigger.className = "w-full text-center py-8 text-indigo-500 col-span-full flex justify-center items-center gap-2";
        trigger.innerHTML = `<i class="fas fa-spinner fa-spin text-lg"></i> Memuat buku lainnya...`;
        
        container.appendChild(trigger);
        
        // Mulai pantau elemen ini
        observer.observe(trigger);
    }

    function renderBooks(books) {
        const container = document.getElementById('book-list-container');
        
        if ((!books || books.length === 0) && currentPage === 1) {
            container.innerHTML = `
                <div class="w-full text-center py-20 text-gray-500 col-span-full">
                    <div class="bg-gray-100 p-6 rounded-full mb-4 shadow-inner inline-block">
                        <i class="fas fa-search text-5xl text-gray-300"></i>
                    </div>
                    <p>Tidak ada buku ditemukan.</p>
                </div>`;
            return;
        }

        books.forEach(book => {
            const card = document.createElement('div');
  
            card.className = 'bg-white rounded-xl shadow-md hover:shadow-2xl transition-all duration-300 cursor-pointer group flex flex-col overflow-hidden w-[35vw] sm:w-[24vw] md:w-[18vw] lg:w-[14vw] aspect-[2/3.2] relative border border-gray-100';
            
            card.onclick = () => {
                // Arahkan ke halaman detail admin
                window.location.href = `/buka_buku_admin.html?id=${book.id}`;
            };

            // 1. LABEL TIPE
            let labelType = 'Buku Fisik';
            let labelIcon = '<i class="fas fa-book mr-1"></i>';
            let labelColor = 'bg-indigo-600'; 

            if (book.type === 'Fisik & Ebook') {
                labelType = 'Fisik & Ebook';
                labelIcon = '<i class="fas fa-layer-group mr-1"></i>';
                labelColor = 'bg-purple-600';
            } else if (book.type === 'Ebook') {
                labelType = 'Ebook';
                labelIcon = '<i class="fas fa-tablet-alt mr-1"></i>';
                labelColor = 'bg-blue-600';
            }

            // 2. COVER
            let coverSrc = book.coverFile ? `/${book.coverFile}` : '/img/default_book.png';
            
            // Layout Cover: 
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

            // 3. GENRE BADGES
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

            // 4. TEXT CONTENT 
            card.innerHTML = `
                ${coverHTML}
                <div class="h-[35%] w-full px-2 py-1 flex flex-col justify-center items-center bg-white text-center">
                    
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

            container.appendChild(card);
        });
    }

    if (searchBtn) searchBtn.addEventListener('click', () => loadBooks(true));
    if (searchInput) searchInput.addEventListener('keyup', (e) => { if (e.key === 'Enter') loadBooks(true); });

    // Load awal
    loadBooks(true);
});