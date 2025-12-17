document.addEventListener('DOMContentLoaded', function() {
    const serverErrorEl = document.getElementById('server-error');
    if (serverErrorEl) {
        const serverError = serverErrorEl.value;
        // Pengecekan , mencegah popup "no value" atau popup kosong
        if (serverError && serverError.trim() !== "" && serverError !== "<no value>") {
            setTimeout(() => {
                showPopup('error', 'Registrasi Gagal', serverError);
            }, 500);
        }
    }

    // 2. PREVIEW FOTO PROFIL
    const fotoUpload = document.getElementById("foto-upload");
    if (fotoUpload) {
        fotoUpload.addEventListener("change", function () {
            const file = this.files[0];
            if (!file) return;

            const reader = new FileReader();
            reader.onload = function (e) {
                document.getElementById("profile_picture_data").value = e.target.result;
                document.getElementById("foto-preview").src = e.target.result;
            };
            reader.readAsDataURL(file);
        });
    }

    // 3. INPUT ANGKA SAJA UNTUK NO HP
    const nohpInput = document.getElementById('nohp');
    if (nohpInput) {
        nohpInput.addEventListener('input', function() {
            this.value = this.value.replace(/\D/g,''); 
        });
    }

    // 4. FUNGSI POPUP (GLOBAL)
    window.showPopup = function(type, title, message) {
        const popup = document.getElementById('popup');
        const icon = document.getElementById('popup-icon');
        
        document.getElementById('popup-title').innerText = title;
        document.getElementById('popup-message').innerText = message;

        if (type === 'success') {
            icon.innerHTML = '<i class="fas fa-check-circle text-green-500"></i>';
        } else {
            icon.innerHTML = '<i class="fas fa-exclamation-circle text-red-500"></i>';
        }

        popup.classList.remove('hidden');
        // Trigger animasi CSS
        setTimeout(() => {
            popup.classList.add('show');
        }, 10);
    };

    window.closePopup = function() {
        const popup = document.getElementById('popup');
        popup.classList.remove('show');
        
        setTimeout(() => {
            popup.classList.add('hidden');
        }, 300); // Sesuaikan dengan durasi transition CSS
    };

    // 5. FUNGSI LANJUT KE STEP 2
    window.lanjutKeStep2 = function() {
        const nama = document.getElementById('nama').value;
        const alamat = document.getElementById('alamat').value;
        const nohp = document.getElementById('nohp').value;
        const email = document.getElementById('email').value;
        const fotoUpload = document.getElementById('foto-upload');
        const profilePictureData = document.getElementById('profile_picture_data');

        // Validasi Data Lengkap
        if (!nama || !alamat || !nohp || !email || !fotoUpload.files[0]) {
            showPopup('error', 'Data Belum Lengkap', 'Mohon lengkapi Nama, Alamat, No HP, Email, dan Foto Profil.');
            return;
        }

        // Proses File Reader untuk memastikan gambar siap sebelum pindah step
        const reader = new FileReader();
        reader.onload = function(e) {
            // Set value ke hidden inputs untuk Step 2
            document.getElementById('hidden-nama').value = nama;
            document.getElementById('hidden-alamat').value = alamat;
            document.getElementById('hidden-nohp').value = nohp;
            document.getElementById('hidden-email').value = email;
            document.getElementById('hidden-profile-picture').value = e.target.result;

            // Ganti Tampilan
            document.getElementById('step1').style.display = 'none';
            document.getElementById('step2').style.display = 'block';
        };
        reader.readAsDataURL(fotoUpload.files[0]);
    };
});