console.log("manajemen_anggota.js loaded");

document.addEventListener("DOMContentLoaded", () => {
    const container = document.getElementById('member-list-container');
    const searchInput = document.getElementById('search-input');
    const searchBtn = document.getElementById('search-button');
    const tabActive = document.getElementById('tab-active');
    const tabBlacklist = document.getElementById('tab-blacklist');

    // --- Modal Edit Role ---
    const roleModal = document.getElementById('role-modal');
    const roleModalContent = document.getElementById('role-modal-content');
    const modalUsername = document.getElementById('modal-username');
    const modalUserId = document.getElementById('modal-userid');
    const modalRoleSelect = document.getElementById('modal-role-select');
    const btnCancelRole = document.getElementById('btn-cancel-role');
    const btnSaveRole = document.getElementById('btn-save-role');

    // --- Modal Tambah Anggota ---
    const btnTambah = document.getElementById("btn-tambah-anggota");
    const modalTambah = document.getElementById("tambah-anggota-modal");
    const modalContentTambah = document.getElementById("tambah-anggota-content");
    const btnBatal = document.getElementById("btn-batal-tambah");
    const formTambah = document.getElementById("form-tambah-anggota");

    let currentTab = 'active';
    let allMembers = [];

    // ==============================
    // 1. Switch Tab
    // ==============================
    function switchTab(tabName) {
        currentTab = tabName;

        tabActive.className = "px-4 py-2 border-b-2 border-transparent text-gray-700 hover:text-indigo-600 hover:border-indigo-600 transition font-medium";
        tabBlacklist.className = "px-4 py-2 border-b-2 border-transparent text-gray-700 hover:text-red-600 hover:border-red-600 transition font-medium";

        if (tabName === 'active') {
            tabActive.classList.remove("border-transparent", "text-gray-700");
            tabActive.classList.add("border-indigo-600", "text-indigo-600");
        } else {
            tabBlacklist.classList.remove("border-transparent", "text-gray-700");
            tabBlacklist.classList.add("border-red-600", "text-red-600");
        }

        renderMembers();
    }

    tabActive.addEventListener('click', () => switchTab('active'));
    tabBlacklist.addEventListener('click', () => switchTab('blacklist'));

    // ==============================
    // 2. Load Members
    // ==============================
    async function loadMembers(query = '') {
        container.innerHTML = '<p class="text-center text-gray-500 mt-10"><i class="fas fa-spinner fa-spin"></i> Memuat daftar anggota...</p>';
        try {
            let url = '/api/members';
            if (query) url += '?search=' + encodeURIComponent(query);

            const res = await fetch(url);
            allMembers = await res.json();
            renderMembers();
        } catch (err) {
            console.error(err);
            container.innerHTML = '<p class="text-center text-red-500">Gagal memuat data anggota.</p>';
        }
    }

    // ==============================
    // 3. Render Members
    // ==============================
    function renderMembers() {
        container.innerHTML = '';

        const filtered = allMembers.filter(m => {
            if (currentTab === 'active') return !m.IsBlacklisted;
            if (currentTab === 'blacklist') return m.IsBlacklisted;
            return true;
        });

        if (filtered.length === 0) {
            container.innerHTML = `<div class="flex flex-col items-center justify-center py-10 text-gray-400">
                <i class="fas fa-users-slash text-4xl mb-2"></i>
                <p>Tidak ada data ${currentTab === 'active' ? 'anggota aktif' : 'blacklist'} ditemukan.</p>
            </div>`;
            return;
        }

        filtered.forEach(m => {
            const card = document.createElement('div');
            card.className = 'bg-white p-4 rounded-xl shadow-sm border border-gray-200 hover:shadow-md transition flex flex-col md:flex-row gap-4 items-center justify-between w-full';

            const imgSrc = m.ProfilePicture || '/img/default_user.png';

            const leftDiv = document.createElement('div');
            leftDiv.className = 'flex flex-row items-center gap-4 w-full md:w-auto';
            leftDiv.innerHTML = `
                <div class="relative w-16 h-16 flex-shrink-0">
                    <img src="${imgSrc}" class="w-16 h-16 rounded-full object-cover border-2 ${m.IsBlacklisted ? 'border-red-500 grayscale' : 'border-indigo-500'}">
                    ${m.IsBlacklisted ? '<div class="absolute -bottom-1 -right-1 bg-red-600 text-white text-[10px] px-1.5 py-0.5 rounded-full border border-white">BLOCKED</div>' : ''}
                </div>
                <div>
                    <h3 class="font-bold text-lg text-gray-800">${m.Fullname} ${m.Email === 'archelscuritypw@gmail.com' ? '<i class="fas fa-crown text-yellow-500 ml-1" title="Super Admin"></i>' : ''}</h3>
                    <p class="text-gray-500 text-sm">@${m.Username}</p>
                    <p class="text-indigo-600 text-xs mt-1 bg-indigo-50 px-2 py-0.5 rounded inline-block">${m.Email}</p>
                    <span class="text-xs text-gray-400 ml-2 capitalize">${m.Role}</span>
                </div>
            `;

            const rightDiv = document.createElement('div');
            rightDiv.className = 'flex gap-2 w-full md:w-auto mt-2 md:mt-0 justify-end';

        if (m.Email === 'archelscuritypw@gmail.com') {
            const badge = document.createElement('span');
            badge.className = 'px-3 py-1.5 bg-gray-100 text-gray-500 rounded text-xs font-bold border border-gray-300';
            badge.innerText = "Protected Account";
            rightDiv.appendChild(badge);
        } else {
            if (!m.IsBlacklisted) {
                const editBtn = document.createElement('button');
                editBtn.className = 'px-3 py-1.5 bg-yellow-500 text-white hover:bg-yellow-600 rounded text-sm font-medium transition flex items-center gap-1 shadow-sm';
                editBtn.innerHTML = '<i class="fas fa-edit"></i> Edit Role';
                editBtn.onclick = () => openEditRoleModal(m);
                rightDiv.appendChild(editBtn);
            }

            const actionBtn = document.createElement('button');
            if (m.IsBlacklisted) {
                actionBtn.className = 'px-3 py-1.5 bg-green-600 text-white hover:bg-green-700 rounded text-sm font-medium transition flex items-center gap-1 shadow-sm';
                actionBtn.innerHTML = '<i class="fas fa-trash-restore"></i> Pulihkan Akun';
                actionBtn.onclick = () => restoreUser(m);
            } else {
                actionBtn.className = 'px-3 py-1.5 bg-red-600 text-white hover:bg-red-700 rounded text-sm font-medium transition flex items-center gap-1 shadow-sm';
                actionBtn.innerHTML = '<i class="fas fa-ban"></i> Blacklist Akun';
                actionBtn.onclick = () => blacklistUser(m);
            }
            rightDiv.appendChild(actionBtn);

            // === Tombol Hapus Akun ===
            const deleteBtn = document.createElement('button');
            deleteBtn.className = 'px-3 py-1.5 bg-red-700 text-white hover:bg-red-800 rounded text-sm font-medium transition flex items-center gap-1 shadow-sm';
            deleteBtn.innerHTML = '<i class="fas fa-trash-alt"></i> Hapus Akun';
            deleteBtn.onclick = () => deleteUser(m);
            rightDiv.appendChild(deleteBtn);
        }

            card.appendChild(leftDiv);
            card.appendChild(rightDiv);
            container.appendChild(card);
        });
    }

    // ==============================
    // 4. Modal Edit Role
    // ==============================
    function openEditRoleModal(user) {
        modalUsername.textContent = user.Fullname;
        modalUserId.value = user.ID;
        modalRoleSelect.value = user.Role;

        roleModal.classList.remove('hidden');
        setTimeout(() => {
            roleModal.classList.remove('opacity-0');
            roleModalContent.classList.remove('scale-95');
            roleModalContent.classList.add('scale-100');
        }, 10);
    }

    function closeRoleModal() {
        roleModal.classList.add('opacity-0');
        roleModalContent.classList.remove('scale-100');
        roleModalContent.classList.add('scale-95');
        setTimeout(() => roleModal.classList.add('hidden'), 200);
    }

    btnCancelRole.addEventListener('click', closeRoleModal);
    btnSaveRole.addEventListener('click', async () => {
        const id = modalUserId.value;
        const newRole = modalRoleSelect.value;

        try {
            const res = await fetch(`/api/members/${id}/role`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ role: newRole })
            });
            if (res.ok) {
                alert('Role berhasil diperbarui!');
                closeRoleModal();
                loadMembers(searchInput.value.trim());
            } else {
                alert('Gagal mengubah role');
            }
        } catch (err) {
            console.error(err);
            alert('Terjadi kesalahan koneksi');
        }
    });

    roleModal.addEventListener('click', e => {
        if (e.target === roleModal) closeRoleModal();
    });

    // ==============================
    // 5. Blacklist & Restore
    // ==============================
    async function blacklistUser(user) {
        const reason = prompt(`PERINGATAN: Akun @${user.Username} akan di-blacklist.\nMasukkan alasan:`);

        if (!reason) return;
        if (!confirm("Yakin ingin memblacklist user ini?")) return;

        try {
            const res = await fetch('/api/members/blacklist', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ user_id: user.ID, action: 'blacklist', reason: reason.trim() })
            });
            if (res.ok) {
                alert('User berhasil di-blacklist.');
                loadMembers(searchInput.value.trim());
            } else alert('Gagal melakukan blacklist.');
        } catch (err) {
            console.error(err);
            alert('Terjadi kesalahan koneksi.');
        }
    }

    async function restoreUser(user) {
        if (!confirm(`Pulihkan akses untuk @${user.Username}?`)) return;
        try {
            const res = await fetch('/api/members/blacklist', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ user_id: user.ID, action: 'restore', reason: '' })
            });
            if (res.ok) {
                alert('Akses user berhasil dipulihkan.');
                loadMembers(searchInput.value.trim());
            } else alert('Gagal memulihkan user.');
        } catch (err) {
            console.error(err);
            alert('Terjadi kesalahan koneksi.');
        }
    }

    // Hapus Anggotas
async function deleteUser(user) {
    if (!confirm(`Apakah Anda yakin ingin menghapus akun @${user.Username}? Tindakan ini tidak bisa dibatalkan!`)) return;

    try {
        const res = await fetch(`/api/members/${user.ID}`, {
            method: 'DELETE'
        });

        const result = await res.json();

        if (res.ok && result.status === 'ok') {
            alert('Akun berhasil dihapus.');
            loadMembers(searchInput.value.trim());
        } else {
            alert('Gagal menghapus akun: ' + (result.message || 'Unknown error'));
        }
    } catch (err) {
        console.error(err);
        alert('Terjadi kesalahan koneksi.');
    }
}


    // ==============================
    // 6. Modal Tambah Anggota
    // ==============================
    if (btnTambah && modalTambah && modalContentTambah && btnBatal && formTambah) {
        btnTambah.addEventListener("click", () => {
            modalTambah.classList.remove("hidden");
            setTimeout(() => {
                modalTambah.classList.remove("opacity-0");
                modalContentTambah.classList.remove("scale-95");
                modalContentTambah.classList.add("scale-100");
            }, 10);
        });

        function closeModalTambah() {
            modalTambah.classList.add("opacity-0");
            modalContentTambah.classList.remove("scale-100");
            modalContentTambah.classList.add("scale-95");
            setTimeout(() => modalTambah.classList.add("hidden"), 200);
        }

        btnBatal.addEventListener("click", closeModalTambah);
        modalTambah.addEventListener("click", e => {
            if (e.target === modalTambah) closeModalTambah();
        });

        formTambah.addEventListener("submit", async (e) => {
            e.preventDefault();
            const formData = new FormData(formTambah);

            try {
                const res = await fetch("/admin/tambah_anggota", {
                    method: "POST",
                    body: formData
                });
                if (res.ok) {
                    alert("Anggota berhasil ditambahkan");
                    closeModalTambah();
                    formTambah.reset();
                    loadMembers();
                } else alert("Gagal menambahkan anggota");
            } catch (err) {
                console.error(err);
                alert("Terjadi kesalahan server");
            }
        });
    }

    // ==============================
    // 7. Search
    // ==============================
    if (searchBtn && searchInput) {
        searchBtn.addEventListener('click', () => loadMembers(searchInput.value.trim()));
        searchInput.addEventListener('keyup', e => {
            if (e.key === 'Enter') loadMembers(searchInput.value.trim());
        });
    }

    // ==============================
    // 8. Init
    // ==============================
    switchTab('active');
    loadMembers();
});
