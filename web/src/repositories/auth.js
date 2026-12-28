import {usersClient} from "./user";
import {trainerClient, trainingsClient} from "./trainings";

const TOKEN_KEY = 'token'

export const Auth = {
    setToken(token) {
        localStorage.setItem(TOKEN_KEY, token)
        setApiClientsAuth(token)
    },

    getToken() {
        return localStorage.getItem(TOKEN_KEY)
    },

    logout() {
        localStorage.removeItem(TOKEN_KEY)
        localStorage.removeItem('role')
        setApiClientsAuth(null)

        return Promise.resolve()
    },

    isLoggedIn() {
        const token = this.getToken()
        return !!token && expiresAt(token) > Date.now()
    },
}

function expiresAt(token) {
    try {
        const payload = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
        return JSON.parse(atob(payload)).exp * 1000
    } catch (e) {
        return 0
    }
}

export function setApiClientsAuth(token) {
    usersClient.authentications['bearerAuth'].accessToken = token
    trainerClient.authentications['bearerAuth'].accessToken = token
    trainingsClient.authentications['bearerAuth'].accessToken = token
}
