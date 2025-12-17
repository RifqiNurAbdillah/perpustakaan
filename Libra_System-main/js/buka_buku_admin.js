// Ambil ID buku dari URL
const params = new URLSearchParams(window.location.search);
const bookId = params.get('id');

// Elemen detail
const detailCoverImg = document.getElementById('detail-cover-img');
const detailCoverBg = document.getElementById('detail-cover-bg');
const detailTitle = document.getElementById('detail-title');
const detailAuthor = document.getElementById('detail-author');
const detailTahun = document.getElementById('detail-tahun');
const detailKategori = document.getElementById('detail-kategori');
const detailGenre = document.getElementById('detail-genre');
const detailJenis = document.getElementById('detail-jenis');
const detailSynopsis = document.getElementById('detail-synopsis');
const btnEdit = document.getElementById('btn-edit');
const btnHapus = document.getElementById('btn-hapus');
const locationDisplay = document.getElementById('detail-location');
const detailDenda = document.getElementById('detail-denda');
const stockDisplay = document.getElementById('detail-stock');

// Elemen edit
const editBar = document.getElementById('edit-book-bar-container');
const editForm = document.getElementById('edit-book-form');
const cancelEditBtn = document.getElementById('cancel-edit-btn');
const editTitle = document.getElementById('edit-title');
const editAuthor = document.getElementById('edit-author');
const editYear = document.getElementById('edit-year');
const editCategory = document.getElementById('edit-category');
const editType = document.getElementById('edit-type');
const editGenre = document.getElementById('edit-genre');
const editLokasi = document.getElementById('edit-lokasi');
const editSynopsis = document.getElementById('edit-synopsis');
const editDenda = document.getElementById('edit-fineAmount');
const editStock = document.getElementById('edit-stockMax');

// Data buku saat ini
let bookData = null;

async function loadBookDetail() {
    if(!bookId) {
        alert("ID buku tidak ditemukan!");
        return;
    }

    try {
        // PERBAIKAN: Tambahkan ?id=${bookId}
        // Ini memaksa backend mencari buku ini saja, walau dia buku lama.
        const res = await fetch(`/books?id=${bookId}`); 
        const books = await res.json();

        // Karena backend mengembalikan array, kita cek isinya
        if(!books || books.length === 0) {
            alert("Buku tidak ditemukan di database!");
            window.location.href = "/admin";
            return;
        }

        // PERBAIKAN: Ambil index 0 (karena hasil pencarian ID pasti cuma 1)
        const book = books[0]; 

        bookData = book; // simpan data buku

        // --- Render Data ke HTML ---
        let coverPath = book.coverFile ? '/' + book.coverFile : '/img/default_book.png';
    
        // Set Gambar Utama
        if (detailCoverImg) detailCoverImg.src = coverPath;
        
        // Set Background Blur
        if (detailCoverBg) detailCoverBg.style.backgroundImage = `url('${coverPath}')`;
        detailTitle.textContent = book.title;
        detailAuthor.textContent = book.author;
        detailTahun.textContent = book.year;
        detailKategori.textContent = book.category || '-';
        detailGenre.textContent = book.genre || '-';
        detailJenis.textContent = `ID: ${book.id} | Tipe: ${book.type}`;
        detailSynopsis.textContent = book.description;
        locationDisplay.textContent = book.location || '-'; 

        // Update Stok UI
        if (book.type === "Ebook") {
            stockDisplay.style.display = 'none'; 
        } else {
            stockDisplay.style.display = 'block'; 
            stockDisplay.textContent = `Stok: ${book.stock || 0}`;
        }

        // Simpan ID di tombol aksi
        btnEdit.dataset.bookId = book.id;
        btnHapus.dataset.bookId = book.id;

    } catch(err) {
        console.error(err);
        alert("Gagal memuat data buku.");
    }
}
// Tombol Hapus
btnHapus.addEventListener('click', async () => {
    const id = btnHapus.dataset.bookId;
    if(confirm("Yakin ingin menghapus buku ini?")) {
        try {
            const res = await fetch(`/books/${id}`, { method: 'DELETE' });
            if(res.ok) {
                alert("Buku berhasil dihapus!");
                window.location.href = '/admin';
            } else {
                alert("Gagal menghapus buku.");
            }
        } catch(err) {
            console.error(err);
            alert("Terjadi kesalahan saat menghapus buku.");
        }
    }
});

// Tombol Edit
btnEdit.addEventListener('click', () => {
    if (!bookData) return;

    editForm.reset();

    // Isi value form
    editTitle.value = bookData.title || '';
    editAuthor.value = bookData.author || '';
    editYear.value = bookData.year || '';
    editCategory.value = bookData.category || '';
    editType.value = bookData.type || ''; // Ini akan memicu perubahan UI via refreshEditModalUI
    editGenre.value = bookData.genre || '';
    editSynopsis.value = bookData.description || '';
    editLokasi.value = bookData.location || '';
    
    let safeStock = Number(bookData.stock);
    if (isNaN(safeStock)) safeStock = 0;
    editStock.value = safeStock;

    let fineAmount = 0;
    if (bookData.fineAmount !== undefined && bookData.fineAmount !== null) {
        fineAmount = Number(bookData.fineAmount);
    }
    editDenda.value = fineAmount;

    document.getElementById('edit-book-id').value = bookData.id;

    // --- TAMBAHAN: Panggil fungsi toggle UI agar tampilan sesuai tipe saat ini ---
    if (window.refreshEditModalUI) {
        window.refreshEditModalUI();
    }

    editBar.classList.remove('hidden');
    editBar.scrollIntoView({ behavior: 'smooth' });
});


// Tombol Batal
cancelEditBtn.addEventListener('click', () => editBar.classList.add('hidden'));

loadBookDetail();

// Submit form edit
editForm.addEventListener('submit', async (e) => {
    e.preventDefault();

    const formData = new FormData(editForm);

    // Ganti synopsis -> description
    formData.set('description', formData.get('synopsis'));
    formData.delete('synopsis');

    // === DENDA AMAN ===
    let fineAmount = Number(formData.get('fineAmount'));
    if (isNaN(fineAmount)) fineAmount = 0;
    formData.set('fineAmount', fineAmount);

    // === STOK AMAN, MIRIP DENDA ===
let safeStock = Number(formData.get('stock'));
if (isNaN(safeStock)) safeStock = 0;
formData.set('stock', safeStock);



    try {
        const res = await fetch('/books/update', {
            method: 'POST',
            body: formData
        });

        const data = await res.json();
        if (data.success) {
            alert(data.message);
            editBar.classList.add('hidden');
            location.reload();
        } else {
            alert("Gagal memperbarui buku: " + data.message);
        }
    } catch (err) {
        console.error(err);
        alert("Terjadi kesalahan saat memperbarui buku");
    }
});



// Tombol batal
document.getElementById('cancel-edit-btn').addEventListener('click', () => {
    editBar.classList.add('hidden');
});

