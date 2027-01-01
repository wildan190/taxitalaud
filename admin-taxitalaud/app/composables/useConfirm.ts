/**
 * Dialog konfirmasi berbasis SweetAlert2 dengan tampilan senada panel admin.
 * SweetAlert2 dimuat dinamis agar tidak dieksekusi saat render sisi server.
 */

/** Opsi dialog konfirmasi. */
export interface ConfirmOptions {
  /** Judul dialog. */
  title: string
  /** Penjelasan singkat tindakan. */
  text?: string
  /** Label tombol setuju. */
  confirmText?: string
  /** Label tombol batal. */
  cancelText?: string
  /** Warna tombol setuju. */
  tone?: 'primary' | 'error' | 'warning'
}

/** Warna tombol SweetAlert2 untuk tiap tone. */
const TONE_COLOR: Record<NonNullable<ConfirmOptions['tone']>, string> = {
  primary: '#00A155',
  error: '#dc2626',
  warning: '#d97706'
}

/**
 * Menyediakan `confirm()` yang mengembalikan `true` bila pengguna menyetujui.
 */
export function useConfirm() {
  /**
   * Menampilkan dialog konfirmasi ringkas.
   */
  async function confirm(options: ConfirmOptions): Promise<boolean> {
    const { default: Swal } = await import('sweetalert2')
    const result = await Swal.fire({
      title: options.title,
      text: options.text,
      icon: 'warning',
      showCancelButton: true,
      confirmButtonText: options.confirmText ?? 'Lanjutkan',
      cancelButtonText: options.cancelText ?? 'Batal',
      confirmButtonColor: TONE_COLOR[options.tone ?? 'primary'],
      cancelButtonColor: '#71717a',
      reverseButtons: true,
      customClass: {
        popup: 'rounded-2xl',
        confirmButton: 'rounded-lg',
        cancelButton: 'rounded-lg'
      }
    })
    return result.isConfirmed
  }

  return { confirm }
}
