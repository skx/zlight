# zlight

A trivial wrapper that uses my ziglib library to allow turning the group "lighting" on/off via a remote



## About

This assumes there is a switch called "4-way-switch", and a group called "lighting":

* Single click of (any) button turns the group on.
* Double click of (any) button turns the group off.



## Configuration

CLI parameters specify the MQ connection details, run with `-help` for details.

Otherwise the group and switch names are hardcoded for the moment.  If I have more switches in the future that will change



## Links

* Applications
  * [zalert](https://github.com/skx/zalert) - Signal an alert by flashing bulbs which are turned on.
  * [zlight](https://github.com/skx/zlight) - Set the state of a lighting group, via a remote.
  * [zswitch](https://github.com/skx/zswitch) - Simple CLI to change state of zigbee switches.
  * [zweb](https://github.com/skx/zweb) - Simple WebUI for switch-devices.
* Library
  * [ziglib](https://github.com/skx/ziglib/) - Common library for accessing a Zigbee2mqtt rabbitmq host directly.  Used by both zswitch and zweb.
