<template>
  <v-dialog v-model="dialog" max-width="600px" content-class="tw-m-0">
    <v-card>
      <v-card-title>
        <span class="tw-text-xl tw-font-medium"
          >Konwertuj When2meet na Timeful</span
        >
        <v-spacer />
        <v-btn
          absolute
          @click="$emit('input', false)"
          icon
          class="tw-right-0 tw-mr-2 tw-self-center"
        >
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-card-title>
      <v-card-text class="tw-text-very-dark-gray">
        <p class="tw-mb-4">
          Jeśli ktoś wyśle Ci link do When2meet zamiast do Timeful, możesz go
          przekonwertować w ten sposób:
        </p>
        <ol class="tw-mb-6 tw-list-decimal tw-pl-5">
          <li>Otwórz link do wydarzenia na When2meet.</li>
          <li>Dopisz „better” na początku adresu URL.</li>
          <li>🪄💫✨</li>
          <li>Wyślij nowy link na czat grupy.</li>
        </ol>
        <p>
          Gotowe! Zakres dat, zakres godzin i WSZYSTKIE ISTNIEJĄCE ODPOWIEDZI
          również zostaną skopiowane.
        </p>

        <p class="tw-mb-2 tw-font-medium">Zobacz, jak to zrobić:</p>
        <div class="video-container tw-mb-4">
          <!-- Replace YOUR_YOUTUBE_VIDEO_ID with the actual ID -->
          <iframe
            width="560"
            height="315"
            src="https://www.youtube.com/embed/k7t4ZplhtT8?si=oBv7cevr6gsz09wp"
            title="Odtwarzacz YouTube"
            frameborder="0"
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
            referrerpolicy="strict-origin-when-cross-origin"
            allowfullscreen
          ></iframe>
        </div>
      </v-card-text>
      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn color="primary" text @click="dialog = false"> Rozumiem </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script>
export default {
  name: "When2meetImportDialog",
  props: {
    value: Boolean, // v-model
  },
  computed: {
    dialog: {
      get() {
        return this.value
      },
      set(val) {
        this.$emit("input", val)
      },
    },
  },
}
</script>

<style scoped>
.video-container {
  position: relative;
  padding-bottom: 56.25%; /* 16:9 aspect ratio */
  height: 0;
  overflow: hidden;
}

.video-container iframe {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
}
</style>
