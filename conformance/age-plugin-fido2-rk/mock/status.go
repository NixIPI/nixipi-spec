/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package mock

type status byte

const (
	ok                   status = 0x00
	errInvalidCommand    status = 0x01
	errInvalidParameter  status = 0x02
	errInvalidLength     status = 0x03
	errInvalidCBOR       status = 0x12
	errMissingParameter  status = 0x14
	errUnsupportedAlg    status = 0x26
	errKeyStoreFull      status = 0x28
	errUnsupportedOption status = 0x2B
	errKeepaliveCancel   status = 0x2D
	errNoCredentials     status = 0x2E
	errUserActionTimeout status = 0x2F
	errNotAllowed        status = 0x30
	errPINInvalid        status = 0x31
	errPINBlocked        status = 0x32
	errPINAuthInvalid    status = 0x33
	errPINAuthBlocked    status = 0x34
	errPINNotSet         status = 0x35
	errPUATRequired      status = 0x36
	errUVBlocked         status = 0x3C
	errUVInvalid         status = 0x3F
)
