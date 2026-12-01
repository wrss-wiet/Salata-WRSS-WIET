<template>
  <v-dialog v-model="dialog" max-width="500px" content-class="tw-m-0">
    <v-card>
      <v-card-title>
        <span class="tw-text-xl tw-font-medium">Importuj wydarzenie Timeful</span>
        <v-spacer />
        <v-btn
          absolute
          @click="dialog = false"
          icon
          class="tw-right-0 tw-mr-2 tw-self-center"
        >
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-card-title>
      <v-card-text class="tw-text-very-dark-gray">
        <p class="tw-mb-4">
          Wklej link do wydarzenia z innej instancji Timeful, aby je
          zaimportować razem ze wszystkimi odpowiedziami.
        </p>
        <v-text-field
          v-model="url"
          label="Link do wydarzenia"
          placeholder="https://timeful.app/e/abc123"
          outlined
          dense
          :disabled="loading"
          :error-messages="error"
          @keydown.enter="importEvent"
        />
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn text @click="dialog = false" :disabled="loading">Anuluj</v-btn>
        <v-btn
          color="primary"
          :loading="loading"
          :disabled="!url.trim() || loading"
          @click="importEvent"
        >
          Importuj
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script>
import { post } from "@/utils"

export default {
  name: "TimefulImportDialog",
  props: {
    value: Boolean,
  },
  data: () => ({
    url: "",
    loading: false,
    error: "",
  }),
  computed: {
    dialog: {
      get() {
        return this.value
      },
      set(val) {
        this.$emit("input", val)
        if (!val) {
          this.url = ""
          this.error = ""
        }
      },
    },
  },
  methods: {
    isBlockedUrl(urlStr) {
      try {
        const parsed = new URL(urlStr)
        const hostname = parsed.hostname
        if (hostname === window.location.hostname) return true
        // note, this is just extra client-side validation for optimistic UI. the server checks the outgoing ip properly
        if (
          /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.|127\.|169\.254\.|0\.0\.0\.0|localhost$|\[?::1\]?)/.test(
            hostname
          )
        )
          return true
        return false
      } catch {
        return false
      }
    },
    async importEvent() {
      if (!this.url.trim() || this.loading) return

      if (this.isBlockedUrl(this.url.trim())) {
        this.error = "Import z tego adresu jest niedozwolony."
        return
      }

      this.error = ""
      this.loading = true

      try {
        const result = await post("/events/import", { url: this.url.trim() })
        this.dialog = false
        this.$store.dispatch("showInfo", "Event imported successfully!")
        this.$router.push(`/e/${result.shortId}`)
      } catch (e) {
        const msg = e?.parsed?.error || "Nie udało się zaimportować wydarzenia"
        const errorMessages = {
          "invalid-url": "Nieprawidłowy link. Wpisz poprawny link do wydarzenia Timeful.",
          "remote-fetch-failed": "Nie udało się połączyć ze zdalnym serwerem.",
          "remote-event-not-found": "Nie znaleziono wydarzenia na zdalnym serwerze.",
          "private-address": "Import z tego adresu jest niedozwolony.",
          "remote-responses-failed":
            "Znaleziono wydarzenie, ale nie udało się pobrać odpowiedzi ze zdalnego serwera.",
        }
        this.error = errorMessages[msg] || msg
      } finally {
        this.loading = false
      }
    },
  },
}
</script>
