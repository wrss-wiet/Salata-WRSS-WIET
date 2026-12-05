<template>
  <router-link
    :to="{
      name: linkTo,
      params: { [identifier]: event.shortId ?? event._id },
    }"
  >
    <v-container
      v-ripple
      class="tw-flex tw-min-h-16 tw-items-center tw-justify-between tw-rounded-lg tw-bg-white tw-px-4 tw-py-2.5 tw-text-black tw-drop-shadow tw-transition-all hover:tw-drop-shadow-md sm:tw-py-3"
      :data-ph-capture-attribute-event-id="event._id"
      :data-ph-capture-attribute-event-name="event.name"
    >
      <div class="tw-flex tw-items-center">
        <div
          class="tw-flex tw-size-10 tw-shrink-0 tw-items-center tw-justify-center tw-rounded"
          :class="{
            'tw-bg-pale-green': isOwner,
            'tw-bg-off-white': !isOwner,
          }"
        >
          <v-icon :color="isOwner ? 'green' : 'grey'">{{
            isGroup
              ? "mdi-account-group"
              : isDow
              ? "mdi-calendar-range"
              : event.daysOnly
              ? "mdi-calendar-month"
              : "mdi-calendar"
          }}</v-icon>
        </div>
        <div class="tw-ml-3">
          <div>{{ this.event.name }}</div>
          <div class="tw-text-sm tw-font-light tw-text-very-dark-gray">
            {{ dateString }}
          </div>
        </div>
      </div>
      <div class="tw-min-w-max">
        <div
          v-if="isGroup && !userHasResponded"
          class="tw-inline-block tw-text-sm tw-italic tw-text-gray"
        >
          Invited
        </div>
        <v-chip
          v-else
          small
          class="tw-m-0.5 tw-bg-off-white tw-text-very-dark-gray"
        >
          <v-icon left small> mdi-account-multiple </v-icon>
          {{ this.event.numResponses }}
        </v-chip>
        <v-menu
          v-if="isOwner"
          v-model="showMenu"
          ref="menu"
          :close-on-content-click="false"
          transition="slide-x-transition"
          right
          offset-x
        >
          <template v-slot:activator="{ on, attrs }">
            <v-btn plain icon v-bind="attrs" v-on="on" @click.prevent>
              <v-icon>mdi-dots-vertical</v-icon>
            </v-btn>
          </template>

          <v-list class="tw-py-1" dense>
            <v-list-item @click="copyLink">
              <v-list-item-content>
                <v-list-item-title>Kopiuj link</v-list-item-title>
              </v-list-item-content>
            </v-list-item>
            <v-divider />
            <v-dialog
              v-if="!isGroup"
              v-model="duplicateDialog"
              width="400"
              persistent
            >
              <template v-slot:activator="{ on, attrs }">
                <v-list-item id="duplicate-event-btn" v-bind="attrs" v-on="on">
                  <v-list-item-content>
                    <v-list-item-title>Duplikuj</v-list-item-title>
                  </v-list-item-content>
                </v-list-item>
              </template>
              <v-card>
                <v-card-title>Duplikuj {{ typeText }}</v-card-title>
                <v-card-text>
                  <v-text-field
                    v-model="duplicateDialogOptions.name"
                    required
                    placeholder="Nazwij swoją sałatę..."
                    :disabled="duplicateDialogOptions.loading"
                    hide-details
                    solo
                  />
                  <v-checkbox
                    v-model="duplicateDialogOptions.copyAvailability"
                    label="Kopiuj odpowiedzi"
                    :disabled="duplicateDialogOptions.loading"
                    hide-details
                    class="tw-mt-2"
                  />
                </v-card-text>
                <v-card-actions>
                  <v-spacer />
                  <v-btn
                    text
                    @click="duplicateDialog = false"
                    :disabled="duplicateDialogOptions.loading"
                    >Anuluj</v-btn
                  >
                  <v-btn
                    text
                    color="primary"
                    @click="duplicateEvent"
                    :loading="duplicateDialogOptions.loading"
                    >Potwierdź</v-btn
                  >
                </v-card-actions>
              </v-card>
            </v-dialog>
            <v-menu
              v-if="isOwner"
              right
              offset-x
              :close-on-content-click="false"
              open-on-hover
            >
              <template v-slot:activator="{ on: onMenu, attrs: attrsMenu }">
                <v-list-item
                  v-bind="attrsMenu"
                  v-on="onMenu"
                  class="tw-cursor-pointer tw-pr-1 hover:tw-bg-light-gray"
                >
                  <v-list-item-title>Przenieś do</v-list-item-title>
                  <v-list-item-icon>
                    <v-icon small>mdi-chevron-right</v-icon>
                  </v-list-item-icon>
                </v-list-item>
              </template>
              <v-list dense class="tw-py-1">
                <v-list-item @click="moveEventToFolder(null)" class="tw-pr-1">
                  <v-list-item-title>Bez folderu</v-list-item-title>
                  <v-list-item-action v-if="folderId === null">
                    <v-icon small>mdi-check</v-icon>
                  </v-list-item-action>
                </v-list-item>
                <v-list-item
                  v-for="folder in folders"
                  :key="folder._id"
                  @click="moveEventToFolder(folder._id)"
                  class="tw-pr-1"
                >
                  <v-list-item-title>{{ folder.name }}</v-list-item-title>
                  <v-list-item-action v-if="folder._id === folderId">
                    <v-icon small>mdi-check</v-icon>
                  </v-list-item-action>
                </v-list-item>
              </v-list>
            </v-menu>
            <v-divider />
            <v-list-item @click="_archiveEvent">
              <v-list-item-title>{{
                event.isArchived ? "Przywróć z archiwum" : "Archiwizuj"
              }}</v-list-item-title>
            </v-list-item>
            <v-dialog v-model="removeDialog" width="400" persistent>
              <template v-slot:activator="{ on, attrs }">
                <v-list-item
                  id="delete-event-btn"
                  class="red--text"
                  v-bind="attrs"
                  v-on="on"
                >
                  <v-list-item-content>
                    <v-list-item-title>Usuń {{ typeText }}</v-list-item-title>
                  </v-list-item-content>
                </v-list-item>
              </template>
              <v-card>
                <v-card-title>Czy jesteś pewny?</v-card-title>
                <v-card-text
                  >Czy na pewno chcesz usunąć
                  {{ typeText }}?</v-card-text
                >
                <v-card-actions>
                  <v-spacer />
                  <v-btn text @click="removeDialog = false">Anuluj</v-btn>
                  <v-btn text color="error" @click="removeEvent"
                    >Jestem pewny</v-btn
                  >
                </v-card-actions>
              </v-card>
            </v-dialog>
          </v-list>
        </v-menu>
        <v-icon v-else class="tw-ml-2 tw-mr-1 tw-opacity-75"
          >mdi-chevron-right</v-icon
        >
      </div>
    </v-container>
  </router-link>
</template>

<script>
import {
  getDateRangeStringForEvent,
  _delete,
  isPhone,
  post,
  copyToClipboard,
} from "@/utils"
import { mapActions, mapState } from "vuex"
import { eventTypes } from "@/constants"

export default {
  name: "EventItem",

  props: {
    event: { type: Object, required: true },
    folderId: { type: String, default: null },
  },

  data: () => ({
    showMenu: false,
    duplicateDialog: false,
    duplicateDialogOptions: {
      name: "",
      copyAvailability: false,
      loading: false,
    },
    removeDialog: false,
  }),

  computed: {
    ...mapState(["authUser", "folders"]),
    dateString() {
      return getDateRangeStringForEvent(this.event)
    },
    isOwner() {
      return this.event.ownerId === this.authUser._id
    },
    isGroup() {
      return this.event.type === eventTypes.GROUP
    },
    isDow() {
      return this.event.type === eventTypes.DOW
    },
    isSignUp() {
      return this.event.isSignUpForm
    },
    linkTo() {
      if (this.isGroup) {
        return "group"
      } else if (this.isSignUp) {
        return "signUp"
      }

      return "event"
    },
    identifier() {
      if (this.isGroup) {
        return "groupId"
      } else if (this.isSignUp) {
        return "signUpId"
      }
      return "eventId"
    },
    typeText() {
      return this.isGroup ? "group" : "event"
    },
    userHasResponded() {
      return this.event.hasResponded ?? false
    },
  },

  methods: {
    ...mapActions([
      "showError",
      "showInfo",
      "getEvents",
      "setEventFolder",
      "archiveEvent",
      "refreshAuthUser",
    ]),
    _archiveEvent() {
      this.archiveEvent({
        eventId: this.event._id,
        archive: !this.event.isArchived,
      })
    },
    moveEventToFolder(folderId) {
      this.setEventFolder({
        eventId: this.event._id,
        folderId: folderId,
      })
      this.showMenu = false
    },
    async copyLink() {
      /* Copies event link to clipboard */
      const copied = await copyToClipboard(
        `${window.location.origin}/e/${this.event.shortId ?? this.event._id}`
      )
      if (copied) {
        this.showInfo("Link skopiowany do schowka!")
      } else {
        this.showError("Nie udało się skopiować linku.")
      }
      this.showMenu = false
    },
    isPhone() {
      return isPhone(this.$vuetify)
    },
    removeEvent() {
      _delete(`/events/${this.event._id}`)
        .then(() => {
          this.refreshAuthUser()
          this.getEvents()
          this.$refs.menu.save() // NOTE: Not sure why but without this line, the menu persists to the next event.

          this.$posthog?.capture("Event removed", {
            eventId: this.event._id,
            eventName: this.event.name,
            eventDuration: this.event.duration,
            eventDates: this.event.dates,
            eventNotificationsEnabled: this.event.notificationsEnabled,
            eventType: this.event.type,
          })
        })
        .catch((err) => {
          this.showError(
            "Wystąpił problem z usunięciem tego wydarzenia! Spróbuj ponownie później."
          )
        })
    },
    duplicateEvent() {
      this.duplicateDialogOptions.loading = true
      post(`/events/${this.event._id}/duplicate`, {
        eventName: this.duplicateDialogOptions.name,
        copyAvailability: this.duplicateDialogOptions.copyAvailability,
      })
        .then(({ eventId, shortId }) => {
          this.getEvents()
          this.$refs.menu.save() // NOTE: Not sure why but without this line, the menu persists to the next event.

          this.$posthog?.capture("Event duplicated", {
            eventId: eventId,
            eventName: this.duplicateDialogOptions.name,
            eventDuration: this.event.duration,
            eventDates: this.event.dates,
            eventNotificationsEnabled: this.event.notificationsEnabled,
            eventType: this.event.type,
            copyAvailability: this.duplicateDialogOptions.copyAvailability,
          })
        })
        .catch((err) => {
          this.showError(
            "Wystąpił problem ze zduplikowaniem tego wydarzenia! Spróbuj ponownie później."
          )
        })
        .finally(() => {
          this.duplicateDialogOptions.loading = false
        })
    },
  },

  watch: {
    duplicateDialog: {
      immediate: true,
      handler(val) {
        if (val) {
          this.duplicateDialogOptions.name = `Kopiuj ${this.event.name}`
        }
      },
    },
  },
}
</script>
