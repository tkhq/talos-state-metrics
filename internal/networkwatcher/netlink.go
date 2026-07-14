package networkwatcher

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/jsimonetti/rtnetlink/v2"
	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

func (w *Watcher) watchRouteNetlink(ctx context.Context) error {
	conn, err := rtnetlink.Dial(nil)
	if err != nil {
		return fmt.Errorf("open route netlink: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			w.warn("route netlink close failed", "err", err)
		}
	}()

	for _, group := range routeNetlinkGroups() {
		if err := conn.JoinGroup(group.id); err != nil {
			return fmt.Errorf("join route netlink group %s: %w", group.name, err)
		}
	}

	if err := w.emitRouteNetlinkBaseline(conn); err != nil {
		return err
	}

	w.info("network netlink watcher started")

	for ctx.Err() == nil {
		if err := conn.SetReadDeadline(time.Now().Add(w.netlinkReceiveDeadline())); err != nil {
			return fmt.Errorf("set route netlink read deadline: %w", err)
		}

		rtmsgs, nlmsgs, err := conn.Receive()
		if err != nil {
			if isTimeout(err) {
				continue
			}

			return fmt.Errorf("receive route netlink message: %w", err)
		}

		for i := range nlmsgs {
			var rtmsg rtnetlink.Message
			if i < len(rtmsgs) {
				rtmsg = rtmsgs[i]
			}
			w.logRouteNetlinkMessage(nlmsgs[i], rtmsg)
		}
	}

	return nil
}

type routeNetlinkGroup struct {
	id   uint32
	name string
}

func routeNetlinkGroups() []routeNetlinkGroup {
	return []routeNetlinkGroup{
		{id: unix.RTNLGRP_LINK, name: "link"},
		{id: unix.RTNLGRP_IPV4_IFADDR, name: "ipv4_ifaddr"},
		{id: unix.RTNLGRP_IPV6_IFADDR, name: "ipv6_ifaddr"},
		{id: unix.RTNLGRP_IPV4_ROUTE, name: "ipv4_route"},
		{id: unix.RTNLGRP_IPV6_ROUTE, name: "ipv6_route"},
		{id: unix.RTNLGRP_IPV4_RULE, name: "ipv4_rule"},
		{id: unix.RTNLGRP_IPV6_RULE, name: "ipv6_rule"},
		{id: unix.RTNLGRP_NEIGH, name: "neigh"},
	}
}

func (w *Watcher) logRouteNetlinkMessage(nlmsg netlink.Message, rtmsg rtnetlink.Message) {
	operation, resource := routeNetlinkMessageType(nlmsg.Header.Type)
	w.logRouteNetlinkRecord("network netlink change", operation, resource, uint16(nlmsg.Header.Type), rtmsg)
}

func (w *Watcher) logRouteNetlinkRecord(message, operation, resource string, messageType uint16, rtmsg rtnetlink.Message) {
	args := []any{
		"operation", operation,
		"kind", resource,
	}
	if messageType != 0 {
		args = append(args, "message_type", messageType)
	}

	switch msg := rtmsg.(type) {
	case *rtnetlink.LinkMessage:
		args = appendLinkMessage(args, msg)
	case *rtnetlink.AddressMessage:
		args = appendAddressMessage(args, msg)
	case *rtnetlink.RouteMessage:
		args = appendRouteMessage(args, msg)
	case *rtnetlink.NeighMessage:
		args = appendNeighMessage(args, msg)
	case *rtnetlink.RuleMessage:
		args = appendRuleMessage(args, msg)
	default:
		args = append(args, "message", fmt.Sprintf("%T", rtmsg))
	}

	w.info(message, args...)
}

func (w *Watcher) emitRouteNetlinkBaseline(conn *rtnetlink.Conn) error {
	links, err := conn.Link.List()
	if err != nil {
		return fmt.Errorf("list route netlink links: %w", err)
	}
	for i := range links {
		w.logRouteNetlinkRecord("network netlink baseline", "baseline", "link", 0, &links[i])
	}

	addresses, err := conn.Address.List()
	if err != nil {
		return fmt.Errorf("list route netlink addresses: %w", err)
	}
	for i := range addresses {
		w.logRouteNetlinkRecord("network netlink baseline", "baseline", "address", 0, &addresses[i])
	}

	routes, err := conn.Route.List()
	if err != nil {
		return fmt.Errorf("list route netlink routes: %w", err)
	}
	for i := range routes {
		w.logRouteNetlinkRecord("network netlink baseline", "baseline", "route", 0, &routes[i])
	}

	rules, err := conn.Rule.List()
	if err != nil {
		return fmt.Errorf("list route netlink rules: %w", err)
	}
	for i := range rules {
		w.logRouteNetlinkRecord("network netlink baseline", "baseline", "rule", 0, &rules[i])
	}

	neighbors, err := conn.Neigh.List()
	if err != nil {
		return fmt.Errorf("list route netlink neighbors: %w", err)
	}
	for i := range neighbors {
		w.logRouteNetlinkRecord("network netlink baseline", "baseline", "neighbor", 0, &neighbors[i])
	}

	w.info("network netlink baseline complete",
		"links", len(links),
		"addresses", len(addresses),
		"routes", len(routes),
		"rules", len(rules),
		"neighbors", len(neighbors),
	)

	return nil
}

func routeNetlinkMessageType(messageType netlink.HeaderType) (string, string) {
	switch int(messageType) {
	case unix.RTM_NEWLINK:
		return "new", "link"
	case unix.RTM_DELLINK:
		return "delete", "link"
	case unix.RTM_NEWADDR:
		return "new", "address"
	case unix.RTM_DELADDR:
		return "delete", "address"
	case unix.RTM_NEWROUTE:
		return "new", "route"
	case unix.RTM_DELROUTE:
		return "delete", "route"
	case unix.RTM_NEWNEIGH:
		return "new", "neighbor"
	case unix.RTM_DELNEIGH:
		return "delete", "neighbor"
	case unix.RTM_NEWRULE:
		return "new", "rule"
	case unix.RTM_DELRULE:
		return "delete", "rule"
	default:
		return "unknown", "unknown"
	}
}

func appendLinkMessage(args []any, msg *rtnetlink.LinkMessage) []any {
	args = append(args,
		"index", msg.Index,
		"flags", msg.Flags,
		"change", msg.Change,
	)

	if msg.Attributes == nil {
		return args
	}

	args = append(args,
		"name", msg.Attributes.Name,
		"mtu", msg.Attributes.MTU,
		"oper_state", uint8(msg.Attributes.OperationalState),
		"address", msg.Attributes.Address.String(),
	)
	if msg.Attributes.Info != nil {
		args = append(args, "link_kind", msg.Attributes.Info.Kind)
	}
	if msg.Attributes.Carrier != nil {
		args = append(args, "carrier", *msg.Attributes.Carrier)
	}
	if msg.Attributes.Master != nil {
		args = append(args, "master_index", *msg.Attributes.Master)
	}

	return args
}

func appendAddressMessage(args []any, msg *rtnetlink.AddressMessage) []any {
	args = append(args,
		"family", msg.Family,
		"index", msg.Index,
		"prefix_length", msg.PrefixLength,
		"scope", msg.Scope,
		"flags", msg.Flags,
	)

	if msg.Attributes == nil {
		return args
	}

	return append(args,
		"address", ipString(msg.Attributes.Address),
		"local", ipString(msg.Attributes.Local),
		"label", msg.Attributes.Label,
	)
}

func appendRouteMessage(args []any, msg *rtnetlink.RouteMessage) []any {
	table := uint32(msg.Table)
	if msg.Attributes.Table != 0 {
		table = msg.Attributes.Table
	}

	return append(args,
		"family", msg.Family,
		"table", table,
		"dst", ipString(msg.Attributes.Dst),
		"dst_length", msg.DstLength,
		"src", ipString(msg.Attributes.Src),
		"gateway", ipString(msg.Attributes.Gateway),
		"out_iface", msg.Attributes.OutIface,
		"priority", msg.Attributes.Priority,
		"protocol", msg.Protocol,
		"scope", msg.Scope,
		"route_type", msg.Type,
	)
}

func appendNeighMessage(args []any, msg *rtnetlink.NeighMessage) []any {
	args = append(args,
		"family", msg.Family,
		"index", msg.Index,
		"state", msg.State,
		"flags", msg.Flags,
		"neighbor_type", msg.Type,
	)

	if msg.Attributes == nil {
		return args
	}

	return append(args,
		"address", ipString(msg.Attributes.Address),
		"ll_address", msg.Attributes.LLAddress.String(),
		"if_index", msg.Attributes.IfIndex,
	)
}

func appendRuleMessage(args []any, msg *rtnetlink.RuleMessage) []any {
	args = append(args,
		"family", msg.Family,
		"table", msg.Table,
		"dst_length", msg.DstLength,
		"src_length", msg.SrcLength,
		"tos", msg.TOS,
		"action", msg.Action,
		"flags", msg.Flags,
	)

	if msg.Attributes == nil {
		return args
	}

	args = append(args,
		"src", ipStringPtr(msg.Attributes.Src),
		"dst", ipStringPtr(msg.Attributes.Dst),
		"iif", stringPtrValue(msg.Attributes.IIFName),
		"oif", stringPtrValue(msg.Attributes.OIFName),
		"priority", uint32PtrValue(msg.Attributes.Priority),
		"fw_mark", uint32PtrValue(msg.Attributes.FwMark),
		"fw_mask", uint32PtrValue(msg.Attributes.FwMask),
	)
	if msg.Attributes.Table != nil {
		args = append(args, "table_attr", *msg.Attributes.Table)
	}

	return args
}

func ipString(ip net.IP) string {
	if ip == nil {
		return ""
	}

	return ip.String()
}

func ipStringPtr(ip *net.IP) string {
	if ip == nil {
		return ""
	}

	return ip.String()
}

func stringPtrValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func uint32PtrValue(value *uint32) uint32 {
	if value == nil {
		return 0
	}

	return *value
}
