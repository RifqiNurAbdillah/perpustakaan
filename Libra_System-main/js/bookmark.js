console.log("bookmark.js loaded");
document.addEventListener("DOMContentLoaded", () => {
    const container = document.getElementById('book-list-container');
    const searchInput = document.getElementById('search-input');
    const searchBtn = document.getElementById('search-button');
    const totalLabel = document.getElementById('total-bookmarks');

    let allBookmarks = [];

    searchBtn.addEventListener('click', () => filterBookmarks(searchInput.value));
    searchInput.addEventListener('keyup', (e) => filterBookmarks(searchInput.value));

    loadBookmarks();

    async function loadBookmarks() {
        container.innerHTML = '<p class="col-span-full text-center text-gray-400 mt-10"><i class="fas fa-spinner fa-spin text-2xl"></i> Memuat daftar bookmark...</p>';
        try {
            const res = await fetch('/api/bookmarks', { credentials: 'include' });
            if(!res.ok) throw new Error('Gagal fetch');
            allBookmarks = await res.json();
            renderBooks(allBookmarks);
        } catch(err) {
            console.error(err);
            container.innerHTML = '<p class="col-span-full text-center text-red-500">Gagal memuat bookmark.</p>';
        }
    }

    function filterBookmarks(query) {
        const lowerQ = query.toLowerCase().trim();
        const filtered = allBookmarks.filter(b => b.title.toLowerCase().includes(lowerQ));
        renderBooks(filtered);
    }

    function renderBooks(books) {
        if(totalLabel) totalLabel.textContent = `${books.length} Buku`;
        container.innerHTML = '';
        
        if(!books || books.length === 0) {
            container.innerHTML = `
                <div class="col-span-full text-center py-20 text-gray-500">
                    <div class="bg-gray-100 p-6 rounded-full mb-4 shadow-inner inline-block">
                        <i class="fas fa-bookmark text-gray-300 text-5xl"></i>
                    </div>
                    <p>Tidak ada bookmark ditemukan.</p>
                </div>`;
            return;
        }

        books.forEach(book => {
            const card = document.createElement('div');
            
            // STYLE KARTU: aspect-[2/3.2] (Agak panjang) + Ukuran Lebar Kecil (35vw di mobile)
            card.className = 'bg-white rounded-xl shadow-md hover:shadow-2xl transition-all duration-300 cursor-pointer group flex flex-col overflow-hidden w-[35vw] sm:w-[24vw] md:w-[18vw] lg:w-[14vw] aspect-[2/3.2] relative border border-gray-100';
             
            card.onclick = (e) => {
                if(e.target.closest('.delete-bm-btn')) return;
                window.location.href = `/buka_buku_member.html?id=${book.id}`;
            };

            // --- 1. LABEL TIPE ---
            let labelType = 'Fisik';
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

            // --- 2. GENRE BADGE (Font Mobile: text-[10px]) ---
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

            let coverSrc = book.coverFile ? `/${book.coverFile}` : '/img/default_book.png';
            
            // --- 3. TOMBOL HAPUS ---
            const deleteBtnHTML = `
                <button class="delete-bm-btn absolute top-2 right-2 w-8 h-8 flex items-center justify-center bg-red-500 text-white rounded-full hover:bg-red-700 transition shadow-lg z-30 border-2 border-white transform hover:scale-110"
                        title="Hapus dari Bookmark" data-id="${book.id}">
                    <i class="fas fa-trash-alt text-xs"></i>
                </button>
            `;

            // --- 4. COVER (72% - Label Font Mobile: text-[10px]) ---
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

                ${deleteBtnHTML}
            </div>`;

            // --- 5. TEXT CONTENT ---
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

            const deleteBtn = card.querySelector('.delete-bm-btn');
            deleteBtn.addEventListener('click', (e) => {
                e.stopPropagation();
                handleDeleteBookmark(book.id, book.title, card);
            });

            container.appendChild(card);
        });
    }

    async function handleDeleteBookmark(bookId, title, cardElement) {
        if (!confirm(`Hapus "${title}" dari bookmark?`)) return;
        try {
            const res = await fetch("/bookmark", {
                method: "DELETE",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ bookId: parseInt(bookId) }),
                credentials: "include"
            });
            const data = await res.json();
            if (data.success) {
                allBookmarks = allBookmarks.filter(b => b.id !== bookId);
                cardElement.style.transition = "all 0.3s ease";
                cardElement.style.opacity = "0";
                cardElement.style.transform = "scale(0.9)";
                setTimeout(() => { 
                    renderBooks(allBookmarks); 
                    if(searchInput.value) filterBookmarks(searchInput.value);
                }, 300);
            } else {
                alert("Gagal menghapus.");
            }
        } catch (err) { alert("Kesalahan koneksi."); }
    }
});