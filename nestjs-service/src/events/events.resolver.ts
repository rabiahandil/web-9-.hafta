import { Resolver, Query, Mutation, Args, ID, ResolveField, Parent, Context } from '@nestjs/graphql';
import { EventsService } from './events.service';
import { EventType } from './entities/event.entity';
import { UserType } from '../users/entities/user.entity';
import { PrismaService } from '../prisma/prisma.service';
import { UseGuards, UnauthorizedException, BadRequestException } from '@nestjs/common';
import { JwtAuthGuard } from '../auth/jwt-auth.guard';

@Resolver(() => EventType)
export class EventsResolver {
  constructor(
    private readonly eventsService: EventsService,
    private readonly prisma: PrismaService,
  ) {}

  @Query(() => [EventType])
  async events() {
    const result = await this.eventsService.findAll({});
    return result.data;
  }

  @Query(() => EventType)
  async event(@Args('id', { type: () => ID }) id: string) {
    return this.eventsService.findOne(+id);
  }

  @UseGuards(JwtAuthGuard)
  @Query(() => [EventType])
  async myEvents(@Context() context: any) {
    const userReq = context.req.user;
    if (!userReq) throw new UnauthorizedException();
    
    return this.prisma.user.findUnique({ where: { id: userReq.userId } }).joinedEvents();
  }

  @UseGuards(JwtAuthGuard)
  @Mutation(() => EventType)
  async joinEvent(
    @Args('eventId', { type: () => ID }) eventId: string,
    @Context() context: any,
  ) {
    const userId = context.req.user.userId;
    const event = await this.prisma.event.findUnique({
      where: { id: +eventId },
      include: { _count: { select: { participants: true } } },
    });

    if (!event) throw new BadRequestException('Event not found');
    if (event._count.participants >= event.maxParticipants) {
      throw new BadRequestException('Event is full');
    }

    return this.prisma.event.update({
      where: { id: +eventId },
      data: {
        participants: {
          connect: { id: userId },
        },
      },
    });
  }

  @UseGuards(JwtAuthGuard)
  @Mutation(() => Boolean)
  async leaveEvent(
    @Args('eventId', { type: () => ID }) eventId: string,
    @Context() context: any,
  ) {
    const userId = context.req.user.userId;
    await this.prisma.event.update({
      where: { id: +eventId },
      data: {
        participants: {
          disconnect: { id: userId },
        },
      },
    });
    return true;
  }

  // Handle N+1 using Prisma's fluent API
  @ResolveField(() => [UserType])
  async participants(@Parent() event: EventType) {
    return this.prisma.event.findUnique({ where: { id: event.id } }).participants();
  }
}
