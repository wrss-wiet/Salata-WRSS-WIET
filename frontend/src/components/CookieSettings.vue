<template>
  <div class="mx-auto tw-w-full md:tw-w-2/3 lg:tw-w-1/2 tw-px-5 tw-pt-10">
    <h2 class="tw-mb-2.5 tw-text-xl tw-font-semibold">Pliki cookie</h2>
    <div class="tw-mb-5 tw-flex tw-flex-col tw-gap-6">
      <div class="tw-rounded-lg tw-border tw-bg-white tw-p-5">
        <strong class="tw-text-gray-800 tw-text-base tw-font-semibold">
          Niezbędne pliki cookie
        </strong>
        <p class="tw-text-gray-600 tw-mt-2 tw-text-sm tw-leading-relaxed">
          Sałata używa wyłącznie plików cookie niezbędnych do działania
          serwisu: utrzymania sesji po zalogowaniu oraz zapamiętania
          ustawień w przeglądarce (np. tej informacji o cookies). Nie można
          ich wyłączyć, bo bez nich serwis nie działa poprawnie.
        </p>
      </div>

      <div class="tw-rounded-lg tw-border tw-bg-white tw-p-5">
        <strong class="tw-text-gray-800 tw-text-base tw-font-semibold">
          Analityka i reklamy
        </strong>
        <p class="tw-text-gray-600 tw-mt-2 tw-text-sm tw-leading-relaxed">
          Nie używamy plików cookie analitycznych ani reklamowych i nie
          śledzimy, jak korzystasz z serwisu.
        </p>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: "CookieSettings",
}
</script>
